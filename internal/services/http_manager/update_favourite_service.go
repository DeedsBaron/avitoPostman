package http_manager

import (
	"fmt"

	"cURLito/internal/models/dto"
)

func (s *Service) UpdateFavouriteService(serviceName, methodName string, update dto.UpdateRepository) error {
	err := s.repo.UpdateFavouriteService(s.ctx, serviceName, methodName, update)
	if err != nil {
		return fmt.Errorf("repo.UpdateFavouriteService: %w", err)
	}

	return nil
}
