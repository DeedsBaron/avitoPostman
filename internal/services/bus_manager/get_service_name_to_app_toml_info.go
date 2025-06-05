package bus_manager

import (
	"bufio"
	"bytes"
	"cURLito/internal/models"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const (
	pattern = "avito service debug" // Основной паттерн по которму будем искать порты (avito service run пока нет)
)

func (s *Service) GetServiceNameToAppTomlInfo() ([]models.AppTomlInfo, error) {
	pids, err := getPIDs(pattern)
	if err != nil {
		return nil, err
	}

	if len(pids) == 0 {
		log.Printf("No processes found for pattern: %q", pattern)
		return nil, nil
	}

	serviceNameToAppTomlInfo := make(map[string]models.AppTomlInfo)
	for _, pid := range pids {
		cwd, err := getCwdByPID(pid)
		if err != nil {
			log.Printf("Skipping PID %s: %v", pid, err)
			continue
		}

		envPath := filepath.Join(cwd, ".env.paas")
		appInfo, err := getServiceNameAndUrl(envPath)
		if err != nil {
			log.Printf("Skipping PID %s: %v", pid, err)
			continue
		}

		serviceNameToAppTomlInfo[appInfo.AppName] = appInfo
	}

	res := make([]models.AppTomlInfo, 0, len(serviceNameToAppTomlInfo))
	for k, v := range serviceNameToAppTomlInfo {
		res = append(res, models.AppTomlInfo{
			DatabusUrl: v.DatabusUrl,
			AppName:    k,
		})
	}

	sort.Slice(res, func(i, j int) bool {
		return res[i].AppName < res[j].AppName
	})

	return res, nil
}

func getPIDs(pattern string) ([]string, error) {
	cmdStr := fmt.Sprintf(`ps aux | grep "%s" | grep -v grep`, pattern)
	cmd := exec.Command("/bin/sh", "-c", cmdStr)

	var stderr bytes.Buffer

	cmd.Stderr = &stderr

	output, err := cmd.Output()
	stdErrStr := stderr.String()
	if err != nil && len(stdErrStr) == 0 {
		return nil, errors.New("не обнаружено запущенных инстансов датабаса")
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

func getServiceNameAndUrl(envPath string) (models.AppTomlInfo, error) {
	file, err := os.Open(envPath)
	if err != nil {
		return models.AppTomlInfo{}, fmt.Errorf("failed to open .env.paas: %w", err)
	}
	defer file.Close()

	appInfo := models.AppTomlInfo{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		switch {
		case strings.HasPrefix(line, "APP_NAME="):
			appInfo.AppName = strings.Trim(strings.TrimPrefix(line, "APP_NAME="), ` '"`)
		case strings.HasPrefix(line, "LOCAL_SERVICE_DATA_BUS_URL="):
			appInfo.DatabusUrl = strings.Trim(strings.TrimPrefix(line, "LOCAL_SERVICE_DATA_BUS_URL="), ` "'`)
		}
	}
	if err := scanner.Err(); err != nil {
		return models.AppTomlInfo{}, fmt.Errorf("sgetServiceNameAndUrl: canner error: %w", err)
	}

	if appInfo.AppName == "" || appInfo.DatabusUrl == "" {
		return models.AppTomlInfo{}, fmt.Errorf("missing APP_NAME or LOCAL_SERVICE_DATA_BUS_URL in %s", envPath)
	}

	return appInfo, nil
}
