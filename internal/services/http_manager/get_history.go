package http_manager

import (
	"fmt"

	"cURLito/internal/models"
)

func (s *Service) GetHistory() ([]models.History, error) {
	servicesList, err := s.repo.GetHistory(s.ctx)
	if err != nil {
		return nil, fmt.Errorf("repo.GetHistory: %w", err)
	}

	return servicesList, nil
}
