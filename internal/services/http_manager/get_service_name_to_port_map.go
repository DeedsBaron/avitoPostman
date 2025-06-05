package http_manager

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	pattern = "avito service debug" // Основной паттерн по которму будем искать порты (avito service run пока нет)
)

func (s *Service) GetServiceNameToPortMap() (map[string]string, error) {
	pids, err := getPIDs(pattern)
	if err != nil {
		return nil, err
	}

	if len(pids) == 0 {
		log.Printf("No processes found for pattern: %q", pattern)
		return map[string]string{}, nil
	}

	results := make(map[string]string)
	for _, pid := range pids {
		cwd, err := getCwdByPID(pid)
		if err != nil {
			log.Printf("Skipping PID %s: %v", pid, err)
			continue
		}

		envPath := filepath.Join(cwd, ".env.paas")
		appName, serviceURL, err := getServiceNameAndUrl(envPath)
		if err != nil {
			log.Printf("Skipping PID %s: %v", pid, err)
			continue
		}

		port, err := parsePortFromURL(serviceURL)
		if err != nil {
			log.Printf("Skipping PID %s: %v", pid, err)
			continue
		}

		results[appName] = port
	}

	return results, nil
}

func getPIDs(pattern string) ([]string, error) {
	cmdStr := fmt.Sprintf(`ps aux | grep "%s" | grep -v grep`, pattern)
	cmd := exec.Command("/bin/sh", "-c", cmdStr)

	var stderr bytes.Buffer

	cmd.Stderr = &stderr

	output, err := cmd.Output()
	stdErrStr := stderr.String()
	if err != nil && len(stdErrStr) == 0 {
		return nil, fmt.Errorf("Для подстановки порта необходимо запустить avito service debug и сам сервис")
	} else if err != nil && len(stdErrStr) != 0 {
		return nil, fmt.Errorf("failed to run ps command: %v", stdErrStr)
	}

	lines := strings.Split(string(output), "\n")
	var pids []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		pids = append(pids, fields[1])
	}

	return pids, nil
}

func getCwdByPID(pid string) (string, error) {
	cmdStr := fmt.Sprintf(`lsof -p %s`, pid)
	cmd := exec.Command("/bin/sh", "-c", cmdStr)

	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to run lsof for PID %s: %w", pid, err)
	}

	for _, line := range strings.Split(string(output), "\n") {
		// Ищем строку с " cwd " (пробелы важны, чтобы не поймать "NCWD" или другое)
		if strings.Contains(line, " cwd ") {
			fields := strings.Fields(line)
			if len(fields) > 0 {
				// Эта штука нужна для кейсов, когда сервис находится в директории с пробелами /Users/someuser/my\ awesome\ dir/
				return strings.Join(fields[8:], " "), nil
			}
		}
	}

	return "", fmt.Errorf("cwd not found for PID %s", pid)
}

func getServiceNameAndUrl(envPath string) (string, string, error) {
	file, err := os.Open(envPath)
	if err != nil {
		return "", "", fmt.Errorf("failed to open .env.paas: %w", err)
	}
	defer file.Close()

	var serviceName, serviceURL string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "APP_NAME=") {
			serviceName = strings.Trim(strings.TrimPrefix(line, "APP_NAME="), ` '"`)
		} else if strings.HasPrefix(line, "SERVICE_URL=") {
			serviceURL = strings.Trim(strings.TrimPrefix(line, "SERVICE_URL="), ` "'`)
		}
	}
	if err := scanner.Err(); err != nil {
		return "", "", fmt.Errorf("sgetServiceNameAndUrl: canner error: %w", err)
	}

	if serviceName == "" || serviceURL == "" {
		return "", "", fmt.Errorf("missing APP_NAME or SERVICE_URL in %s", envPath)
	}

	return serviceName, serviceURL, nil
}

func parsePortFromURL(serviceURL string) (string, error) {
	u, err := url.Parse(serviceURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse serviceURL: %w", err)
	}

	port := u.Port()
	if port == "" {
		return "", fmt.Errorf("no port found in service URL: %s", serviceURL)
	}
	return port, nil
}
