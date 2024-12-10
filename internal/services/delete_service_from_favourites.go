package services

import (
	"fmt"
)

func (a *App) DeleteServiceFromFavourites(serviceName string) error {
	err := a.repo.DeleteServiceFromFavourites(a.ctx, serviceName)
	if err != nil {
		return fmt.Errorf("repo.DeleteServiceFromFavourites: %w", err)
	}

	return nil
}
