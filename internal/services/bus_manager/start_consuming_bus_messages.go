package bus_manager

import (
	"cURLito/internal/models"
	"cURLito/internal/models/dto"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/AlekSi/pointer"
	"github.com/labstack/gommon/log"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"go.avito.ru/gl/observability/v2"
	"go.avito.ru/gl/service-data-bus-client/databus"
)

const (
	HttpHandhsakeTimeout = 3 * time.Second
)

func (s *Service) StartConsumingBusMessages(consumeInfo models.ConsumeInfo) error {
	if v, ok := s.consumersWg[consumeInfo.TopicName]; ok && v.isRunning {
		log.Infof("busManager service has already started consuming bus messages: for topic: %s", consumeInfo.TopicName)
		return nil
	}

	if consumeInfo.ClientID == "" {
		consumeInfo.ClientID = fmt.Sprintf("%s_%s_%d", curlitoClientID, s.authProvider.GetUser().Login, time.Now().UnixNano())
	}

	if consumeInfo.Threads == 0 {
		consumeInfo.Threads = 1
	}

	offset, err := parseOffset(consumeInfo.Offset)
	if err != nil {
		return fmt.Errorf("parseOffset: %w", err)
	}

	options := []databus.Option{
		databus.WithURL(consumeInfo.Url),
		databus.WithClientID(consumeInfo.ClientID),
		databus.WithRoute(consumeInfo.Route),
		databus.WithOffset(offset),
		databus.WithConsumeBatchSize(1),
		databus.WithObserver(observability.New()),
		databus.WithHandshakeTimeout(HttpHandhsakeTimeout),
		databus.WithTLSCertificate(s.authProvider.GetUser().Cert),
	}

	consumer, err := databus.New(options...)
	if err != nil {
		return fmt.Errorf("failed to create producer: %w", err)
	}

	log.Infof("consuming messages from busType: %s, topic %s, offset: %s, url: %s, clientID: %s",
		consumeInfo.BusType, consumeInfo.TopicName, consumeInfo.Offset, consumeInfo.Url, consumeInfo.ClientID)

	cancelCtx, cancel := context.WithCancel(context.Background())

	handler := s.consumeHandler(consumeInfo)
	s.consumersWg[consumeInfo.TopicName] = &ConsumerWG{
		wg:        &sync.WaitGroup{},
		cancel:    cancel,
		isRunning: true,
	}

	s.consumersWg[consumeInfo.TopicName].wg.Add(consumeInfo.Threads)
	for i := 0; i < consumeInfo.Threads; i++ {
		go func(id int) {
			defer s.consumersWg[consumeInfo.TopicName].wg.Done()

			var v interface{}
			err := consumer.Consume(
				cancelCtx,
				consumeInfo.TopicName,
				&v,
				handler,
			)
			if err != nil && !errors.Is(err, context.Canceled) {
				log.Errorf("thread: %d, consumer.Consume %v", i, err)
			}
		}(i)
	}

	err = s.repo.UpdateFavouriteBus(s.ctx, consumeInfo.BusType, consumeInfo.TopicName, dto.UpdateBus{
		IsConsuming: pointer.To(true),
	})
	if err != nil {
		return fmt.Errorf("repo.UpdateFavouriteBus: %w", err)
	}

	return nil
}

func parseOffset(offset string) (int, error) {
	var number int
	switch offset {
	case "newest":
		number = databus.OffsetNewest
	case "oldest":
		number = databus.OffsetOldest
	default:
		// time format?
		if t, err := time.Parse(time.RFC3339, offset); err == nil {
			number = int(t.UnixMilli())
		} else if strings.HasPrefix(offset, "now-") {
			durationString := strings.TrimPrefix(offset, "now-")
			duration, err := time.ParseDuration(durationString)
			if err != nil {
				return 0, fmt.Errorf("неверное значение для формата %q: %w", offset, err)
			}
			number = int(time.Now().Add(-duration).UnixMilli())
		} else {
			var number int
			var err error
			if number, err = strconv.Atoi(offset); err != nil {
				return 0, fmt.Errorf("неверное значение оффсета: %q, %w", offset, err)
			}
			t = time.UnixMilli(int64(number))
			if t.Year() < time.Now().Year() {
				return 0, fmt.Errorf("слишком маленькое значение оффсета: %q, возможно вы указали его в секундах вместо миллисекунд", offset)
			}

			return number, nil
		}
		if number < 0 {
			return 0, fmt.Errorf("заданный offset приводит к отрицательному времени начала чтения: %s", offset)
		}
	}

	return number, nil
}

func (s *Service) consumeHandler(consumeInfo models.ConsumeInfo) func(messages []interface{}, metas []interface{}) (int, error) {
	counter := uint64(0)

	return func(messages []interface{}, metas []interface{}) (int, error) {
		processed := 0

		for i := range metas {
			meta := metas[i].(*databus.Meta)
			ctx := meta.Context()
			select {
			case <-ctx.Done():
				log.Infof("stopping consuming: %s", consumeInfo.TopicName)
				return processed, nil
			default:
			}

			runtime.EventsEmit(s.ctx, "msgConsumed", models.ConsumeEvent{
				Payload:   string(meta.Payload()),
				Timestamp: meta.Timestamp().Format(time.RFC3339),
				Key:       string(meta.Key()),
				TopicName: consumeInfo.TopicName,
			})

			log.Infof("consumed message and emitted msgConsumed, payload: %s", string(meta.Payload()))

			processed++

			newValue := atomic.AddUint64(&counter, 1)
			if consumeInfo.Limit > 0 && newValue >= consumeInfo.Limit {
				// todo подумать как засинкать лучше остановку
				//s.cancel()

				return processed, nil
			}
		}

		return len(messages), nil
	}
}
