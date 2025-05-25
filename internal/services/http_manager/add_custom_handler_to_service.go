package http_manager

import (
	"fmt"

	"cURLito/internal/models"
)

func (s *Service) AddCustomHandlerToService(serviceName string, methodName string, methodType string) error {
	err := s.repo.CreateFavouriteServiceBatch(s.ctx, []models.FavouriteService{
		{
			ServiceName:    serviceName,
			MethodName:     methodName,
			JsonSchema:     "{\n}",
			DefaultHeaders: s.makeDefaultHeaders(),
			MethodType:     methodType,
			IsApico:        true,
		},
	})

	if err != nil {
		return fmt.Errorf("repo.CreateFavouriteServiceBatch: %w", err)
	}

	return nil
}
