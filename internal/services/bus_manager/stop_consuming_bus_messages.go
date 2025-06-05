package bus_manager

import (
	"cURLito/internal/models/dto"
	"fmt"

	"github.com/AlekSi/pointer"
	"github.com/labstack/gommon/log"
)

func (s *Service) StopConsumingBusMessages(busType, topicName string) error {
	if _, ok := s.consumersWg[topicName]; !ok {
		return nil
	}

	if s.consumersWg[topicName].cancel != nil {
		s.consumersWg[topicName].cancel()
	}

	s.consumersWg[topicName].wg.Wait()
	s.consumersWg[topicName].isRunning = false

	err := s.repo.UpdateFavouriteBus(s.ctx, busType, topicName, dto.UpdateBus{
		IsConsuming: pointer.To(false),
	})
	if err != nil {
		return fmt.Errorf("repo.UpdateFavouriteBus: %w", err)
	}

	log.Infof("BusManager service has stopped consuming bus messages: for busType: %s, topic: %s", busType, topicName)
	return nil
}
