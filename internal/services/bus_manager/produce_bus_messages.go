package bus_manager

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"cURLito/internal/models"

	"github.com/DisposaBoy/JsonConfigReader"
	"github.com/labstack/gommon/log"
	"go.avito.ru/gl/observability/v2"
	"go.avito.ru/gl/service-data-bus-client/databus"
)

const (
	curlitoClientID = "curlito"
	produceTimeout  = 10 * time.Second
)

func (s *Service) ProduceBusMessages(produceInfo models.ProduceInfo) error {
	if produceInfo.ClientID == "" {
		produceInfo.ClientID = fmt.Sprintf("%s_%s_%d", curlitoClientID, s.authProvider.GetUser().Login, time.Now().UnixNano())
	}

	options := []databus.Option{
		databus.WithURL(produceInfo.Url),
		databus.WithClientID(produceInfo.ClientID),
		databus.WithObserver(observability.New()),
		databus.WithHandshakeTimeout(HttpHandhsakeTimeout),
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

		compactedPayload := new(bytes.Buffer)
		if err = json.Compact(compactedPayload, cleanedPayload.Bytes()); err != nil {
			return fmt.Errorf("failed to compact payload: %w", err)
		}

		rawMessage := databus.RawMessage{Key: key, Payload: compactedPayload.Bytes()}

		produceCtx, cancel := context.WithTimeout(s.ctx, produceTimeout)
		err := producer.Produce(produceCtx, produceInfo.TopicName, []interface{}{rawMessage})
		cancel()

		if err == nil {
			log.Infof("message was produced: %v", produceInfo)
			continue
		}

		if produceInfo.StopOnErr {
			return fmt.Errorf("message was not produced: %w", err)
		}

		log.Errorf("skipped message production producerInfo: %v, err: %v", produceInfo, err)
	}

	return nil
}
