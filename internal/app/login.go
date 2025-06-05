package app

import (
	"bytes"
	"cURLito/internal/generated/rpc/clients/service_releases"
	"cURLito/internal/services/auth_provider"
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

	acsClient "cURLito/internal/clients/api-composition-storage"
	paasApiClient "cURLito/internal/clients/paas-api"
	srClient "cURLito/internal/clients/service-releases"
	"cURLito/internal/generated/rpc/clients/api_composition_storage"
	"cURLito/internal/generated/rpc/clients/paas_api"
	"cURLito/internal/models"
	"cURLito/internal/utils/client_factory"
)

func (a *App) Login() error {
	var err error

	// init
	user, err := avitoLogin()
	if err != nil {
		return err
	}

	authProvider := auth_provider.New(user)

	// Clients
	transportOption := briefrpc.WithAppendTransportOptions(
		transport.WithAppName(authProvider.GetUser().Login),
		transport.WithTLSCertificateFiles(authProvider.GetUser().CrtCertPath, authProvider.GetUser().KeyCertPath),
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
	paasApiCli := paasApiClient.New(client_factory.New[paas_api.Server](transportOption))
	apiSchemaStorageCli := acsClient.New(client_factory.New[api_composition_storage.Server](transportOption))
	serviceReleasesCli := srClient.New(client_factory.New[service_releases.Server](transportOption))

	httpClientExecutor, err := a.initHttpClientExecutor(authProvider)
	if err != nil {
		return fmt.Errorf("initHttpClientExecutor: %w", err)
	}

	// Set services clients
	a.httpManagerClientSetter.SetClients(authProvider, paasApiCli, apiSchemaStorageCli, httpClientExecutor, serviceReleasesCli)
	a.busManagerClientSetter.SetClients(authProvider, paasApiCli)

	return nil
}

func avitoLogin() (models.User, error) {
	var (
		login, crtPath, keyPath string
	)

	var stdout, stderr bytes.Buffer

	err := os.Setenv("PATH", "/usr/bin:/bin:/usr/sbin:/sbin:~/bin:/usr/local/bin")
	if err != nil {
		return models.User{}, fmt.Errorf("os.Setenv: %w", err)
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
		return models.User{}, errors.New("avito command not found in sh $PATH, please add it and reload the app")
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
		return models.User{}, errors.New(stdOutMsg)
	}

	log.Printf("avito login stdOut: %s", stdOutMsg)

	re := regexp.MustCompile(`Привет, \x1b\[33m([^\x1b ]+)`)
	match := re.FindStringSubmatch(stdout.String())
	if len(match) < 2 {
		return models.User{}, errors.New("could not extract the name from the output")
	}

	login = match[1]

	re = regexp.MustCompile(`\x1b\[35m([^\x1b]+)\x1b\[0m`)

	matches := re.FindAllStringSubmatch(stdout.String(), -1)

	if len(matches) < 2 {
		return models.User{}, errors.New("no certificates paths were found")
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

	return models.User{
		Login:       login,
		CrtCertPath: crtPath,
		KeyCertPath: keyPath,
	}, nil
}

func (a *App) initHttpClientExecutor(authProvider *auth_provider.Service) (*http.Client, error) {
	cert, err := tls.LoadX509KeyPair(authProvider.GetUser().CrtCertPath,
		authProvider.GetUser().KeyCertPath)
	if err != nil {
		return nil, fmt.Errorf("failed load certs: %w", err)
	}

	authProvider.SetTlsCert(&cert)

	return &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				Certificates: []tls.Certificate{cert},
			},
		},
	}, nil
}
