package services

import (
	"fmt"

	"AvitoPostman/internal/models/dto"
)

func (a *App) UpdateFavouriteService(serviceName, methodName string, update dto.UpdateRepository) error {
	err := a.repo.UpdateFavouriteService(a.ctx, serviceName, methodName, update)
	if err != nil {
		return fmt.Errorf("repo.UpdateFavouriteService: %w", err)
	}

	return nil
}
