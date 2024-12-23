package services

import (
	"fmt"

	"AvitoPostman/internal/models"
)

func (a *App) AddCustomHandlerToService(serviceName string, methodName string, methodType string) error {
	err := a.repo.CreateFavouriteServiceBatch(a.ctx, []models.FavouriteService{
		{
			ServiceName:    serviceName,
			BriefMethod:    methodName,
			JsonSchema:     "{\n}",
			DefaultHeaders: a.makeDefaultHeaders(),
			MethodType:     methodType,
		},
	})

	if err != nil {
		return fmt.Errorf("repo.CreateFavouriteServiceBatch: %w", err)
	}

	return nil
}
