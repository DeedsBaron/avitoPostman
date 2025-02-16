package services

import (
	"fmt"

	"cURLito/internal/models"
)

func (a *App) GetHistory() ([]models.History, error) {
	servicesList, err := a.repo.GetHistory(a.ctx)
	if err != nil {
		return nil, fmt.Errorf("repo.GetHistory: %w", err)
	}

	return servicesList, nil
}
