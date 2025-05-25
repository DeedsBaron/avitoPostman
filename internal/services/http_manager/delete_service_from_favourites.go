package http_manager

import (
	"fmt"
)

func (s *Service) DeleteServiceFromFavourites(serviceName string) error {
	err := s.repo.DeleteServiceFromFavourites(s.ctx, serviceName)
	if err != nil {
		return fmt.Errorf("repo.DeleteServiceFromFavourites: %w", err)
	}

	return nil
}
