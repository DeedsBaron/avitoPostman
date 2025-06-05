package auth_provider

import (
	"bytes"
	"cURLito/internal/models"
	"crypto/tls"
	"errors"
	"log"
	"os/exec"
)

type Service struct {
	user models.User
}

func New(user models.User) *Service {
	return &Service{
		user: user,
	}
}

func (s *Service) GetUser() models.User {
	return s.user
}

func (s *Service) SetTlsCert(certificate *tls.Certificate) {
	s.user.Cert = certificate
}

func (s *Service) GetToken() (string, error) {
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
