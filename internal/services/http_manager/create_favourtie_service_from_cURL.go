package http_manager

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"strings"

	"cURLito/internal/models"
	"cURLito/internal/utils"
)

const (
	stgHost                    = "staging.k.avito.ru"
	prodHost                   = "prod.k.avito.ru"
	resourceManagerHost        = "resource-manager.k.avito.ru"
	resourceManagerServiceName = "resource-manager"
)

func (s *Service) CreateFavouriteServiceFromCURL(cURL string) error {
	req, err := utils.ParseCURL(cURL)
	if err != nil {
		return fmt.Errorf("utils.ParseCURL: %w", err)
	}

	headers := make([]models.Header, 0, len(req.Header))

	for k, v := range req.Header {
		headers = append(headers, models.Header{
			Name:  k,
			Value: v,
		})
	}

	parsedURL, err := url.Parse(req.Url)
	if err != nil {
		return fmt.Errorf("url.Parse: %w", err)
	}

	serviceName, methodName := parsedURL.Host, parsedURL.Path

	switch parsedURL.Host {
	case stgHost, prodHost:
		splitted := strings.Split(strings.TrimPrefix(parsedURL.Path, "/"), "/")
		if len(splitted) < 1 {
			return fmt.Errorf("there is no handler in cURL")
		}

		serviceName = splitted[0]
		methodName = splitted[1]
	case resourceManagerHost:
		serviceName = resourceManagerServiceName
		methodName = strings.TrimPrefix(parsedURL.Path, "/")
	}

	var prettyJSON bytes.Buffer

	err = json.Indent(&prettyJSON, []byte(req.Body), "", "  ")
	if err != nil {
		log.Printf("json.Indent: %v", err)
		prettyJSON.Write([]byte(req.Body))
	}

	err = s.repo.CreateFavouriteServiceBatch(s.ctx, []models.FavouriteService{
		{
			ServiceName:    utils.ExtractServiceName(serviceName),
			MethodName:     methodName,
			JsonSchema:     prettyJSON.String(),
			DefaultHeaders: headers,
			MethodType:     req.Method,
			IsApico:        false,
		},
	})
	if err != nil {
		return fmt.Errorf("repo.CreateFavouriteServiceBatc: %w", err)
	}

	return nil
}
