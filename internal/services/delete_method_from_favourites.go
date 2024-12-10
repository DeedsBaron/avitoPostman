package services

import (
	"fmt"
)

func (a *App) DeleteMethodFromFavourites(methodName string) error {
	err := a.repo.DeleteMethodFromFavourites(a.ctx, methodName)
	if err != nil {
		return fmt.Errorf("repo.DeleteMethodFromFavourites: %w", err)
	}

	return nil
}
