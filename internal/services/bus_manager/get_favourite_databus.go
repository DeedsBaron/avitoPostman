package bus_manager

import (
	"cURLito/internal/models"
	"fmt"

	"github.com/AlekSi/pointer"
)

func (s *Service) GetFavouriteBus(busType string) ([]models.FavouriteBusInfo, error) {
	topicNameToFavBusInfo, err := s.repo.GetFavouriteBus(s.ctx, models.FavouriteBusFilter{
		BusType: pointer.To(busType),
	})
	if err != nil {
		return nil, fmt.Errorf("repo.GetFavouriteDatabus: %w", err)
	}

	res := make([]models.FavouriteBusInfo, 0, len(topicNameToFavBusInfo))

	for _, v := range topicNameToFavBusInfo {
		res = append(res, models.FavouriteBusInfo{
			BusType:     busType,
			TopicName:   v.TopicName,
			Description: v.Description,
			Owner:       v.Owner,
			Producers:   v.Producers,
			Consumers:   v.Consumers,
			Schema:      v.Schema,
			IsConsuming: v.IsConsuming,
		})
	}

	return res, nil
}
