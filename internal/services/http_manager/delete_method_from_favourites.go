package http_manager

import (
	"fmt"
)

func (s *Service) DeleteMethodFromFavourites(methodName string) error {
	err := s.repo.DeleteMethodFromFavourites(s.ctx, methodName)
	if err != nil {
		return fmt.Errorf("repo.DeleteMethodFromFavourites: %w", err)
	}

	return nil
}
