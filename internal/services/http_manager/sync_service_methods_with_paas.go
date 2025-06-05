package http_manager

import (
	"fmt"
)

func (s *Service) SyncServiceMethodsWithPaas(serviceName string) error {
	err := s.CreateFavouriteService(serviceName)
	if err != nil {
		return fmt.Errorf("app.CreateFavouriteService: %w", err)
	}

	return nil
}
