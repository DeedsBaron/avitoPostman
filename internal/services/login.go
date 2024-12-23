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

	"go.avito.ru/gl/briefrpc"
	"go.avito.ru/gl/transport-http/v2"

	acsClient "AvitoPostman/internal/clients/api-composition-storage"
	atlasClient "AvitoPostman/internal/clients/atlas"
	schemaClient "AvitoPostman/internal/clients/service-schema"
	"AvitoPostman/internal/generated/rpc/clients/api_composition_storage"
	"AvitoPostman/internal/generated/rpc/clients/atlas"
	"AvitoPostman/internal/generated/rpc/clients/service_schema"
	"AvitoPostman/internal/models"
	"AvitoPostman/internal/utils"
	"AvitoPostman/internal/utils/client_factory"
)

func (a *App) Init() error {
	var err error

	// init
	a.user, err = avitoLogin()
	if err != nil {
		return err
	}

	// Clients
	transoptOption := briefrpc.WithAppendTransportOptions(
		transport.WithAppName(a.user.Login),
		transport.WithTLSCertificateFiles(a.user.CrtCertPath, a.user.KeyCertPath),
	)

	// инициализация клиентов происходит тут а не в Startup, поскольку нужны серты, а их можно достать только после логина,
	// а логин инициализируется только после полного запуска фронта
	a.atlasClient = atlasClient.New(client_factory.New[atlas.Server](transoptOption))
	a.schemaCli = schemaClient.New(client_factory.New[service_schema.Server](transoptOption))
	a.apiSchemaStorageCli = acsClient.New(client_factory.New[api_composition_storage.Server](transoptOption))

	err = a.initHttpClientExecutor()
	if err != nil {
		return fmt.Errorf("initHttpClientExecutor: %w", err)
	}

	// достаем, то что пользователь добавил себе в коллекцию
	favouriteServicesNames, err := a.repo.GetFavouriteServicesGroupedByServiceName(a.ctx)
	if err != nil {
		return fmt.Errorf("repo.GetIsFavouriteByServiceName: %w", err)
	}

	// получаем список всех сервисов
	services, err := a.atlasClient.ListServices(a.ctx)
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

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("error getting home directory: %w", err)
	}

	cmd := exec.Command("/usr/local/bin/avito", "login")
	cmd.Dir = homeDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Run the command
	err = cmd.Run()
	if err != nil {
		log.Printf("/usr/local/bin/avito stderr: %s, stdout: %s, err: %v", stderr.String(), stdout.String(), err)
		return nil, errors.New(stdout.String())
	}

	output := stdout.String()

	re := regexp.MustCompile(`Привет, \x1b\[33m([^\x1b ]+)`)
	match := re.FindStringSubmatch(output)
	if len(match) < 2 {
		return nil, errors.New("could not extract the name from the output")
	}

	login = match[1]

	re = regexp.MustCompile(`\x1b\[35m([^\x1b]+)\x1b\[0m`)

	matches := re.FindAllStringSubmatch(output, -1)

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
