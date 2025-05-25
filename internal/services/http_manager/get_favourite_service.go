package http_manager

import (
	"fmt"

	"cURLito/internal/models"
)

func (s *Service) GetFavouriteServices() ([]models.Service, error) {
	servicesList, err := s.repo.GetFavouriteServices(s.ctx)
	if err != nil {
		return nil, fmt.Errorf("repo.GetFavouriteServices: %w", err)
	}

	return servicesList, nil
}
