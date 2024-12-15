package services

import (
	"fmt"
)

func (a *App) SyncServiceMethodsWithPaas(serviceName string) error {
	err := a.CreateFavouriteService(serviceName)
	if err != nil {
		return fmt.Errorf("app.CreateFavouriteService: %w", err)
	}

	return nil
}
