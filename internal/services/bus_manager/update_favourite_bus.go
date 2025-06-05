package bus_manager

import (
	"fmt"

	"cURLito/internal/models/dto"
)

func (s *Service) UpdateFavouriteBus(busType, topicName string, update dto.UpdateBus) error {
	err := s.repo.UpdateFavouriteBus(s.ctx, busType, topicName, update)
	if err != nil {
		return fmt.Errorf("repo.UpdateFavouriteBus: %w", err)
	}

	return nil
}
