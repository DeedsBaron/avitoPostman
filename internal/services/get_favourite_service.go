package services

import (
	"fmt"

	"AvitoPostman/internal/models"
)

func (a *App) GetFavouriteServices() ([]models.Service, error) {
	servicesList, err := a.repo.GetFavouriteServices(a.ctx)
	if err != nil {
		return nil, fmt.Errorf("repo.GetFavouriteServices: %w", err)
	}

	return servicesList, nil
}
