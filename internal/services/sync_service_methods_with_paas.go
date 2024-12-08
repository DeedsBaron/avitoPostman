package services

import (
	"fmt"
)

func (a *App) SyncServiceMethodsWithPaas(serviceName string) error {
	err := a.DeleteServiceFromFavourites(serviceName)
	if err != nil {
		return fmt.Errorf("app.DeleteServiceFromFavourites: %w", err)
	}
	err = a.CreateFavouriteService(serviceName)
	if err != nil {
		return fmt.Errorf("app.DeleteServiceFromFavourites: %w", err)
	}

	return nil
}
