package http_manager

import (
	"fmt"

	"cURLito/internal/models"

	"github.com/labstack/gommon/log"
)

func (s *Service) GetDeployedReleases(serviceName, env string) ([]models.DeployedReleaseInfo, error) {
	if serviceName == "" {
		return nil, nil
	}
	releases, err := s.serviceReleases.GetDeployedReleasesInfo(s.ctx, serviceName, env)
	if err != nil {
		return nil, fmt.Errorf("repo.GetFavouriteServices: %w", err)
	}

	log.Info("called get custom releases res", releases)

	return releases, nil
}
