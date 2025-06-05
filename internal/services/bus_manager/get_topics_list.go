package bus_manager

import (
	"cURLito/internal/models"
	"fmt"

	"github.com/AlekSi/pointer"
)

func (s *Service) GetTopicsList() ([]models.BusInfo, error) {
	token, err := s.authProvider.GetToken()
	if err != nil {
		return nil, fmt.Errorf("authProvider.GetToken(): %w", err)
	}

	allDatabusTopics, err := s.paasApiClient.ListDatabusTopics(s.ctx, token)
	if err != nil {
		return nil, fmt.Errorf("paasApiClient.ListDatabusTopics: %w", err)
	}

	// достаем, то что пользователь добавил себе в коллекцию
	favTopicNameToTopicInfo, err := s.repo.GetFavouriteBus(s.ctx, models.FavouriteBusFilter{
		BusType: pointer.To(models.BusTypeDatabus),
	})
	if err != nil {
		return nil, fmt.Errorf("repo.GetIsFavouriteByServiceName: %w", err)
	}

	res := make([]models.BusInfo, 0, len(allDatabusTopics))

	for _, t := range allDatabusTopics {
		var isFav bool

		if _, ok := favTopicNameToTopicInfo[t.TopicName]; ok {
			isFav = true
		}

		res = append(res, models.BusInfo{
			BusType:     models.BusTypeDatabus,
			TopicName:   t.TopicName,
			Description: t.Description,
			IsFavourite: isFav,
		})
	}

	return res, nil
}
