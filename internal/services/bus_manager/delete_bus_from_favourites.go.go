package bus_manager

import (
	"fmt"
)

func (s *Service) DeleteBusFromFavourites(busType, topicName string) error {
	err := s.repo.DeleteBusFromFavourites(s.ctx, busType, topicName)
	if err != nil {
		return fmt.Errorf("repo.DeleteBusFromFavourites: %w", err)
	}

	return nil
}
