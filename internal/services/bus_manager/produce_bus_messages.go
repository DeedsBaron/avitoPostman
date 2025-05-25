package bus_manager

import (
	"bytes"
	"cURLito/internal/models"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/DisposaBoy/JsonConfigReader"
	"github.com/labstack/gommon/log"
	"go.avito.ru/gl/observability/v2"
	"go.avito.ru/gl/service-data-bus-client/databus"
)

const (
	curlitoProducerClientID = "curlito"
	produceTimeout          = 10 * time.Second
)

func (s *Service) ProduceBusMessages(produceInfo models.ProduceInfo) error {
	clientID := fmt.Sprintf("%s_%d", curlitoProducerClientID, time.Now().UnixNano())

	url := "ws://127.0.0.1:30162"

	if produceInfo.Env == models.EnvStaging {
		url = "some staging url"
	}

	options := []databus.Option{
		databus.WithURL(url),
		databus.WithClientID(clientID),
		databus.WithObserver(observability.New()),
		databus.WithHandshakeTimeout(3 * time.Second),
		databus.WithTLSCertificate(s.authProvider.GetUser().Cert),
	}

	producer, err := databus.New(options...)
	if err != nil {
		return fmt.Errorf("failed to create producer: %w", err)
	}

	for _, message := range produceInfo.Messages {
		var key []byte
		if message.Key != nil {
			key = []byte(*message.Key)
		}

		cleanedPayload := new(bytes.Buffer)
		if _, err := cleanedPayload.ReadFrom(JsonConfigReader.New(strings.NewReader(message.Payload))); err != nil {
			return fmt.Errorf("failed to clean payload: %w", err)
		}

		rawMessage := databus.RawMessage{Key: key, Payload: cleanedPayload.Bytes()}

		produceCtx, cancel := context.WithTimeout(s.ctx, produceTimeout)
		err := producer.Produce(produceCtx, produceInfo.TopicName, []interface{}{rawMessage})
		cancel()

		if err == nil {
			log.Info("message was produced: %v", produceInfo)
			continue
		}

		if produceInfo.StopOnErr {
			return fmt.Errorf("message was not produced: %w", err)
		}

		log.Error("skipped message production producerInfo: %v, err: %v", produceInfo, err)
	}

	return nil
}
