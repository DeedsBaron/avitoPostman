package bus_manager

import (
	"cURLito/internal/models"
	"fmt"
)

func (s *Service) CreateFavouriteBus(info models.BusInfo) error {
	topicInfo, err := s.GetTopicInfo(info.TopicName)
	if err != nil {
		return fmt.Errorf("s.GetTopicInfo: %w", err)
	}

	var owner *string
	if topicInfo.Owner != nil {
		owner = &topicInfo.Owner.ServiceName
	}

	producers := make([]string, 0, len(topicInfo.Producers))
	for _, producer := range topicInfo.Producers {
		producers = append(producers, producer.ServiceName)
	}

	consumers := make([]string, 0, len(topicInfo.Consumers))
	for _, consumer := range topicInfo.Consumers {
		consumers = append(consumers, consumer.ServiceName)
	}

	err = s.repo.CreateFavouriteBus(s.ctx, []models.FavouriteBusInfo{
		{
			BusType:     info.BusType,
			TopicName:   info.TopicName,
			Description: info.Description,
			Owner:       owner,
			Producers:   producers,
			Consumers:   consumers,
			Schema:      topicInfo.Schema,
		},
	})
	if err != nil {
		return fmt.Errorf("repo.CreateFavouriteBus: %w", err)
	}

	return nil
}
