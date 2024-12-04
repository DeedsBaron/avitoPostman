package services

import (
	"fmt"
)

func (a *App) GetServices() (map[string]bool, error) {
	// достаем, то что пользователь добавил себе в коллекцию
	favouriteServicesNames, err := a.repo.GetFavouriteServicesGroupedByServiceName(a.ctx)
	if err != nil {
		return nil, fmt.Errorf("repo.GetIsFavouriteByServiceName: %w", err)
	}
	// апдейтим список сервисов для поддержания актуального стейта
	for serviceName := range favouriteServicesNames {
		a.servicesNameToIsFavourite[serviceName] = true
	}

	return a.servicesNameToIsFavourite, nil
}
