package http_manager

import (
	"cURLito/internal/utils"
	"fmt"
	"log"
)

func (s *Service) GetServices() (map[string]bool, error) {
	var servicesNameToIsFavourite map[string]bool

	token, err := s.authProvider.GetToken()
	if err != nil {
		return nil, fmt.Errorf("can't get token: %w", err)
	}

	// достаем, то что пользователь добавил себе в коллекцию
	favouriteServicesNames, err := s.repo.GetFavouriteServicesGroupedByServiceName(s.ctx)
	if err != nil {
		return nil, fmt.Errorf("repo.GetIsFavouriteByServiceName: %w", err)
	}

	// получаем список всех сервисов
	services, err := s.paasApiClient.ListServices(s.ctx, token)
	if err != nil {
		log.Fatal("atlasClient.ListServices", err)
	}

	// заводим список сервисов с флагом о том, был ли он добавлен в избранную коллекцию
	servicesNameToIsFavourite = make(map[string]bool, len(services))

	for i := range services {
		trimmedServiceName := utils.ExtractServiceName(services[i].Name)
		// проставляем флажок isFavourite только для тех сервисов, которые попали в бд
		if _, ok := favouriteServicesNames[trimmedServiceName]; ok {
			servicesNameToIsFavourite[trimmedServiceName] = true
		} else {
			servicesNameToIsFavourite[trimmedServiceName] = false
		}
	}

	return servicesNameToIsFavourite, nil
}
