package services

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"time"

	"go.avito.ru/gl/transport-http/v2"

	"go.avito.ru/gl/briefrpc"

	acsClient "AvitoPostman/internal/clients/api-composition-storage"
	paasApiClient "AvitoPostman/internal/clients/paas-api"
	"AvitoPostman/internal/generated/rpc/clients/api_composition_storage"
	"AvitoPostman/internal/generated/rpc/clients/paas_api"
	"AvitoPostman/internal/models"
	"AvitoPostman/internal/utils"
	"AvitoPostman/internal/utils/client_factory"
)

func (a *App) Login() error {
	var err error

	// init
	a.user, err = avitoLogin()
	if err != nil {
		return err
	}

	// Clients
	transportOption := briefrpc.WithAppendTransportOptions(
		transport.WithAppName(a.user.Login),
		transport.WithTLSCertificateFiles(a.user.CrtCertPath, a.user.KeyCertPath),
		transport.WithBreakerEnabled(false),
		transport.WithTimeout(60*time.Second),
		transport.WithConnectionTimeout(3*time.Second),
		transport.WithTLSHandshakeTimeout(5*time.Second),
		transport.WithKeepAliveTimeout(5*time.Minute),
		transport.WithDnsResolveTimeout(3*time.Second),
		transport.WithOnlyIPV4(true),
	)

	// инициализация клиентов происходит тут а не в Startup, поскольку нужны серты, а их можно достать только после логина,
	// а логин инициализируется только после полного запуска фронта
	a.paasApiClient = paasApiClient.New(client_factory.New[paas_api.Server](transportOption))
	a.apiSchemaStorageCli = acsClient.New(client_factory.New[api_composition_storage.Server](transportOption))

	err = a.initHttpClientExecutor()
	if err != nil {
		return fmt.Errorf("initHttpClientExecutor: %w", err)
	}

	// достаем, то что пользователь добавил себе в коллекцию
	favouriteServicesNames, err := a.repo.GetFavouriteServicesGroupedByServiceName(a.ctx)
	if err != nil {
		return fmt.Errorf("repo.GetIsFavouriteByServiceName: %w", err)
	}

	token, err := a.GetToken()
	if err != nil {
		log.Fatal("getToken", err)
	}

	// получаем список всех сервисов
	services, err := a.paasApiClient.ListServices(a.ctx, token)
	if err != nil {
		log.Fatal("atlasClient.ListServices", err)
	}

	// заводим список сервисов с флагом о том, был ли он добавлен в избранную коллекцию
	a.servicesNameToIsFavourite = make(map[string]bool, len(services))

	for i := range services {
		trimmedServiceName := utils.ExtractServiceName(services[i].Name)
		// проставляем флажок isFavourite только для тех сервисов, которые попали в бд
		if _, ok := favouriteServicesNames[trimmedServiceName]; ok {
			a.servicesNameToIsFavourite[trimmedServiceName] = true
		} else {
			a.servicesNameToIsFavourite[trimmedServiceName] = false
		}
	}

	return nil
}

func avitoLogin() (*models.User, error) {
	var (
		login, crtPath, keyPath string
	)

	var stdout, stderr bytes.Buffer

	err := os.Setenv("PATH", "/usr/bin:/bin:/usr/sbin:/sbin:~/bin:/usr/local/bin")
	if err != nil {
		return nil, fmt.Errorf("os.Setenv: %w", err)
	}
	log.Printf("PATH: %s", os.Getenv("PATH"))

	whichAvito := exec.Command("/bin/sh", "-c", "which avito")
	whichAvito.Stdout = &stdout
	whichAvito.Stderr = &stderr
	whichAvito.Env = append(os.Environ(), "PATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin:~/bin")

	err = whichAvito.Run()
	stdOutMsg := stdout.String()
	stdErrMsg := stderr.String()
	if err != nil {
		log.Printf("which avito stdout: %s, stderr: %s, err: %v", stdOutMsg, stdErrMsg, err)
		return nil, errors.New("avito command not found in sh $PATH, please add it and reload the app")
	}

	loginCmd := exec.Command("/bin/sh", "-c", "avito login --skip-self-update")
	stdout.Reset()
	stderr.Reset()
	loginCmd.Stdout = &stdout
	loginCmd.Stderr = &stderr

	err = loginCmd.Run()
	stdOutMsg = stdout.String()
	stdErrMsg = stderr.String()
	if err != nil {
		log.Printf("avito login stderr: %s, err: %v", stdErrMsg, err)
		return nil, errors.New(stdOutMsg)
	}

	log.Printf("avito login stdOut: %s", stdOutMsg)

	re := regexp.MustCompile(`Привет, \x1b\[33m([^\x1b ]+)`)
	match := re.FindStringSubmatch(stdout.String())
	if len(match) < 2 {
		return nil, errors.New("could not extract the name from the output")
	}

	login = match[1]

	re = regexp.MustCompile(`\x1b\[35m([^\x1b]+)\x1b\[0m`)

	matches := re.FindAllStringSubmatch(stdout.String(), -1)

	if len(matches) < 2 {
		return nil, errors.New("no certificates paths were found")
	}

	for i, match := range matches {
		if len(match) > 1 {
			switch i {
			case 0:
				crtPath = match[1]
			case 1:
				keyPath = match[1]
			}
		}
	}

	return &models.User{
		Login:       login,
		CrtCertPath: crtPath,
		KeyCertPath: keyPath,
	}, nil
}

func (a *App) IsLogged() bool {
	if a.user != nil {
		return true
	}

	return false
}

func (a *App) initHttpClientExecutor() error {
	cert, err := tls.LoadX509KeyPair(a.user.CrtCertPath, a.user.KeyCertPath)
	if err != nil {
		return fmt.Errorf("failed load certs: %w", err)
	}

	a.httpExecutor = &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				Certificates: []tls.Certificate{cert},
			},
		},
	}

	return nil
}

func (a *App) GetToken() (string, error) {
	loginCmd := exec.Command("/bin/sh", "-c", "avito login token")
	var stdout, stderr bytes.Buffer
	loginCmd.Stdout = &stdout
	loginCmd.Stderr = &stderr

	err := loginCmd.Run()
	stdOutMsg := stdout.String()
	stdErrMsg := stderr.String()
	if err != nil {
		log.Printf("avito login token stderr: %s, err: %v", stdErrMsg, err)
		return "", errors.New(stdOutMsg)
	}

	return stdOutMsg, nil
}
