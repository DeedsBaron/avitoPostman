package services

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"AvitoPostman/internal/utils"
)

func (a *App) GetServiceNameToPortMap() (map[string]string, error) {
	var stdout, stderr bytes.Buffer

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("error getting home directory: %w", err)
	}

	golandAppPids := exec.Command("/bin/sh", "-c", "/bin/ps aux | grep -v 'grep' | grep '___1go_bu' | awk '{print $2}'")
	golandAppPids.Dir = homeDir
	golandAppPids.Stdout = &stdout
	golandAppPids.Stderr = &stderr

	// Run the command
	err = golandAppPids.Run()
	if err != nil {
		log.Printf("/bin/ps aux | grep -v 'grep' | grep '___1go_bu' | awk '{print $2}' stderr: %s, err: %v",
			stderr.String(), err)
		return nil, fmt.Errorf("error running /bin/ps: %w", err)
	}

	pidsStr := stdout.String()
	splittedPids := strings.Split(pidsStr, "\n")

	golandDebugAppPids := exec.Command("/bin/sh", "-c", "/bin/ps aux | grep -v 'grep' | grep '___go_bui' | awk '{print $2}'")
	golandDebugAppPids.Dir = homeDir
	golandDebugAppPids.Stdout = &stdout
	golandDebugAppPids.Stderr = &stderr

	// Run the command
	err = golandDebugAppPids.Run()
	if err != nil {
		log.Printf("/bin/ps aux | grep -v 'grep' | grep '___1go_bui' | awk '{print $2}' stderr: %s, err: %v",
			stderr.String(), err)
		return nil, fmt.Errorf("error running /bin/ps: %w", err)
	}

	pidsStr = stdout.String()
	splittedPids = append(splittedPids, strings.Split(pidsStr, "\n")...)

	//mainAppPids := exec.Command("/bin/sh", "-c", "/bin/ps aux | grep -v 'grep' | grep 'main' | awk '{print $2}'")
	//mainAppPids.Dir = homeDir
	//stdout.Reset()
	//stderr.Reset()
	//mainAppPids.Stdout = &stdout
	//mainAppPids.Stderr = &stderr
	//
	//err = mainAppPids.Run()
	//if err != nil {
	//	log.Printf("/bin/ps aux | grep -v 'grep' | grep 'main' | awk '{print $2}' stderr: %s, err: %v",
	//		stderr.String(), err)
	//	return nil, fmt.Errorf("error running /bin/ps: %w", err)
	//}

	//pidsStr = stdout.String()
	//splittedPids = append(splittedPids, strings.Split(pidsStr, "\n")...)

	res := make(map[string]string, len(splittedPids))
	for _, pid := range splittedPids {
		if pid == "" {
			continue
		}

		getServiceDir := exec.Command("/bin/sh", "-c", fmt.Sprintf("/usr/sbin/lsof -p %s | grep -e 'cwd' | awk '{print $9}'", pid))
		getServiceDir.Dir = homeDir
		stdout.Reset()
		stderr.Reset()
		getServiceDir.Stdout = &stdout
		getServiceDir.Stderr = &stderr

		err = getServiceDir.Run()
		if err != nil {
			log.Printf("/usr/sbin/lsof -p %s | grep -e 'cwd' | awk '{print $9}' stderr: %s, err: %v",
				pid, stderr.String(), err)
			continue
		}

		if !strings.Contains(stdout.String(), "service") {
			continue
		}

		parts := strings.Split(stdout.String(), "/")
		serviceName := strings.TrimSpace(parts[len(parts)-1])

		getPortCmd := exec.Command("/bin/sh", "-c", fmt.Sprintf("/usr/sbin/lsof -Pan -iTCP -iUDP -p %s | grep 'LISTEN' | awk -F: '{print $2}' | awk '{print $1}'", pid))
		getPortCmd.Dir = homeDir
		stdout.Reset()
		stderr.Reset()
		getPortCmd.Stdout = &stdout
		getPortCmd.Stderr = &stderr

		err = getPortCmd.Run()
		if err != nil {
			log.Printf("/usr/sbin/lsof -Pan -p %s -i | grep -oE ':[0-9]+->' | grep -oE '[0-9]+' stderr: %s, err: %v",
				pid, stderr.String(), err)
			continue
		}

		ports := strings.Split(stdout.String(), "\n")
		var port string
		for _, p := range ports {
			if p == "" {
				continue
			}

			if len(p) == 5 {
				port = p
				res[utils.ExtractServiceName(serviceName)] = strings.TrimSpace(port)
				break
			}
		}
	}

	return res, nil
}
