package bus_manager

import (
	"fmt"

	"cURLito/internal/models/dto"
)

func (s *Service) UpdateFavouriteBus(serviceName, methodName string, update dto.UpdateBus) error {
	err := s.repo.UpdateFavouriteBus(s.ctx, serviceName, methodName, update)
	if err != nil {
		return fmt.Errorf("repo.UpdateFavouriteBus: %w", err)
	}

	return nil
}
