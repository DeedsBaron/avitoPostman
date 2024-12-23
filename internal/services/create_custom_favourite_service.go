package services

import (
	"errors"
	"fmt"
	"strings"

	"AvitoPostman/internal/models"
)

const (
	defaultJsonSchema = "{\n}"
)

func (a *App) CreateCustomService(createStr string) error {
	var serviceName, methodName string
	splitted := strings.Split(createStr, "/")
	switch len(splitted) {
	case 1:
		return errors.New("invalid input there is less than one path splitter (/)")
	case 2:
		serviceName = splitted[0]
		methodName = splitted[1]
	default:
		return errors.New("invalid input there is more than one path splitter (/)")
	}

	favService := []models.FavouriteService{
		{
			ServiceName:    serviceName,
			BriefMethod:    methodName,
			JsonSchema:     defaultJsonSchema,
			DefaultHeaders: a.makeDefaultHeaders(),
		},
	}

	err := a.repo.CreateFavouriteServiceBatch(a.ctx, favService)
	if err != nil {
		return fmt.Errorf("repo.CreateFavouriteServiceBatch: %w", err)
	}

	return nil
}
