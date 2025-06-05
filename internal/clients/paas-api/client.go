package paas_api

import (
	"context"
	"errors"
	"fmt"

	paasApiClient "cURLito/internal/generated/rpc/clients/paas_api"
	"cURLito/internal/models"
	"cURLito/internal/models/dto"
	"cURLito/internal/utils"
)

type Client struct {
	client paasApiClient.Client
}

func New(client paasApiClient.Client) *Client {
	return &Client{client: client}
}

func (c *Client) ListServices(ctx context.Context, token string) ([]models.ServiceList, error) {
	resp, err := c.client.ListServices(ctx, &paasApiClient.ListServicesIn{
		Token: token,
	})
	if err != nil {
		return []models.ServiceList{}, fmt.Errorf("failed to get services list: %w", err)
	}

	if resp.Error != nil {
		return []models.ServiceList{}, errors.New(fmt.Sprintf("failed to get services list: %s", resp.Error.Message))
	}

	if resp.Result == nil {
		return []models.ServiceList{}, fmt.Errorf("services list is empty")
	}

	res := make([]models.ServiceList, 0, len(*resp.Result))

	for _, serviceInfo := range *resp.Result {
		res = append(res, models.ServiceList{
			Name: serviceInfo.Name,
		})
	}

	return res, nil
}

func (c *Client) ListBriefMethodsByServiceName(ctx context.Context, token, serviceName string) (dto.Docs, error) {
	resp, err := c.client.GetServiceBrief(ctx, &paasApiClient.GetServiceBriefIn{
		ServiceName: serviceName,
		Token:       token,
	})
	if err != nil {
		return dto.Docs{}, fmt.Errorf("failed to get services list: %w", err)
	}

	if resp == nil {
		return dto.Docs{}, fmt.Errorf("resp is nil")
	}

	if resp.Error != nil {
		return dto.Docs{}, fmt.Errorf("brief for service: %s details: %s, error: %s", serviceName,
			resp.Error.Details, resp.Error.Message)
	}

	if resp.Result == nil {
		return dto.Docs{}, errors.New("resp result is nil")
	}

	return convertDocsToDto(*resp.Result), nil
}

func (c *Client) GetDatabusParticipantsInfo(ctx context.Context, token, topicName string) (dto.DatabusParticipantsInfo, error) {
	resp, err := c.client.GetBriefEvent(ctx, &paasApiClient.GetBriefEventIn{
		EventName: topicName,
		Token:     token,
	})
	if err != nil {
		return dto.DatabusParticipantsInfo{}, fmt.Errorf("failed to get brief event: %w", err)
	}

	if resp == nil {
		return dto.DatabusParticipantsInfo{}, fmt.Errorf("resp is nil")
	}

	if resp.Result == nil {
		return dto.DatabusParticipantsInfo{}, fmt.Errorf("resp.Result is nil")
	}

	if resp.Error != nil {
		return dto.DatabusParticipantsInfo{}, fmt.Errorf("GetBriefEvent: %s details: %s, error: %s", topicName,
			resp.Error.Details, resp.Error.Message)
	}

	if len(resp.Result.Producers) == 0 && len(resp.Result.Consumers) == 0 {
		// no consumers and no producers: schema does not exist
		return dto.DatabusParticipantsInfo{}, errors.New("schema does not exist")
	}

	var owner *dto.GetBriefSchemaInfo

	if resp.Result.Owner != nil {
		owner = &dto.GetBriefSchemaInfo{
			ServiceName: resp.Result.Owner.ServiceName,
			Owner:       resp.Result.Owner.Owner,
			IsConsumer:  resp.Result.Owner.Consume,
		}
	}

	var producers, consumers []dto.GetBriefSchemaInfo

	if resp.Result.Producers != nil {
		producers = make([]dto.GetBriefSchemaInfo, 0, len(resp.Result.Producers))
		for _, producer := range resp.Result.Producers {
			producers = append(producers, dto.GetBriefSchemaInfo{
				ServiceName: producer.ServiceName,
				Owner:       producer.Owner,
				IsConsumer:  resp.Result.Owner.Consume,
			})
		}
	}

	if resp.Result.Consumers != nil {
		consumers = make([]dto.GetBriefSchemaInfo, 0, len(resp.Result.Consumers))
		for _, consumer := range resp.Result.Consumers {
			consumers = append(consumers, dto.GetBriefSchemaInfo{
				ServiceName: consumer.ServiceName,
				Owner:       consumer.Owner,
				IsConsumer:  resp.Result.Owner.Consume,
			})
		}
	}

	return dto.DatabusParticipantsInfo{
		Owner:     owner,
		Producers: producers,
		Consumers: consumers,
	}, nil
}

func (c *Client) ListDatabusTopics(ctx context.Context, token string) ([]dto.DatabusTopicInfo, error) {
	resp, err := c.client.ListBriefEvents(ctx, &paasApiClient.ListBriefEventsIn{
		Token: token,
	})
	if err != nil {
		return []dto.DatabusTopicInfo{}, fmt.Errorf("failed to ListBriefEvents: %w", err)
	}

	if resp.Error != nil {
		return []dto.DatabusTopicInfo{}, errors.New(fmt.Sprintf("failed to ListBriefEvents: %s", resp.Error.Message))
	}

	if resp.Result == nil {
		return []dto.DatabusTopicInfo{}, fmt.Errorf("brief events list is empty")
	}

	if len(resp.Result.Events) == 0 {
		return []dto.DatabusTopicInfo{}, fmt.Errorf("brief events list is empty")
	}

	res := make([]dto.DatabusTopicInfo, 0, len(resp.Result.Events))

	for _, event := range resp.Result.Events {
		res = append(res, dto.DatabusTopicInfo{
			TopicName:   event.GetName(),
			Description: event.GetDescription(),
		})
	}

	return res, nil
}

func convertDocsToDto(result paasApiClient.GetServiceBriefOutResult) dto.Docs {
	return dto.Docs{
		RpcService: convertRpcDocToDto(result.RpcService),
		BusProduce: covertSchemaDocsToDto(result.BusProduce),
		BusConsume: covertSchemaDocsToDto(result.BusConsume),
	}
}

func covertSchemaDocsToDto(schemaDocs []paasApiClient.SchemaDoc) []dto.SchemaDoc {
	return utils.SliceMap(schemaDocs, func(i int) dto.SchemaDoc {
		schema := schemaDocs[i]
		return dto.SchemaDoc{
			Name:         schema.Name,
			Description:  schema.Description,
			Message:      schema.Message,
			Messages:     convertMessagesToDto(schema.Messages),
			ConstGroups:  convertConstGroupToDto(schema.ConstGroups),
			Deps:         schema.Deps,
			Deprecated:   convertDeprecatedToDto(schema.Deprecated),
			Annotations:  convertAnnotationsToDto(schema.Annotations),
			OwnerName:    schema.OwnerName,
			OwnerConsume: schema.OwnerConsume,
		}
	})
}

func convertRpcDocToDto(rpcDoc *paasApiClient.RpcDoc) *dto.RpcDoc {
	if rpcDoc == nil {
		return nil
	}

	return &dto.RpcDoc{
		Name:        utils.ExtractServiceName(rpcDoc.Name),
		Methods:     convertMethodToDto(rpcDoc.Methods),
		Messages:    convertMessagesToDto(rpcDoc.Messages),
		ConstGroups: convertConstGroupToDto(rpcDoc.ConstGroups),
	}
}

func convertMethodToDto(methods []paasApiClient.Method) []dto.Method {
	return utils.SliceMap(methods, func(i int) dto.Method {
		method := methods[i]
		return dto.Method{
			Idempotent:  method.Idempotent,
			Name:        method.Name,
			Description: method.Description,
			In:          method.In,
			Out:         method.Out,
			Err:         method.Err,
			Deps:        method.Deps,
			Position:    convertPositionToDto(method.Position),
			Deprecated:  convertDeprecatedToDto(method.Deprecated),
			Annotations: convertAnnotationsToDto(method.Annotations),
		}
	})
}

func convertPositionToDto(position paasApiClient.Position) dto.Position {
	return dto.Position{
		Line: position.Line,
		File: position.File,
	}
}

func convertAnnotationsToDto(annotations []paasApiClient.Annotation) []dto.Annotation {
	return utils.SliceMap(annotations, func(i int) dto.Annotation {
		return dto.Annotation(annotations[i])
	})
}

func convertMessagesToDto(messages []paasApiClient.Message) []dto.Message {
	return utils.SliceMap(messages, func(i int) dto.Message {
		msg := messages[i]
		return dto.Message{
			Name:        msg.Name,
			Fields:      convertFieldsToDto(msg.Fields),
			Position:    convertPositionToDto(msg.Position),
			Annotations: convertAnnotationsToDto(msg.Annotations),
		}
	})
}

func convertConstGroupToDto(constGroup []paasApiClient.ConstGroup) []dto.ConstGroup {
	return utils.SliceMap(constGroup, func(i int) dto.ConstGroup {
		constant := constGroup[i]
		return dto.ConstGroup{
			Name:        constant.Name,
			Type:        constant.Type,
			Typed:       constant.Typed,
			Deps:        constant.Deps,
			Values:      convertConstGroupValuesToDto(constant.Values),
			Position:    convertPositionToDto(constant.Position),
			Annotations: convertAnnotationsToDto(constant.Annotations),
		}
	})
}

func convertConstGroupValuesToDto(values []paasApiClient.ConstValue) []dto.ConstValue {
	return utils.SliceMap(values, func(i int) dto.ConstValue {
		val := values[i]
		return dto.ConstValue{
			Name:        val.Name,
			Description: val.Description,
			IntValue:    val.IntValue,
			StringValue: val.StringValue,
			Deps:        val.Deps,
			Position:    convertPositionToDto(val.Position),
			Deprecated:  convertDeprecatedToDto(val.Deprecated),
			Annotations: convertAnnotationsToDto(val.Annotations),
		}
	})
}

func convertFieldsToDto(fields []paasApiClient.Field) []dto.Field {
	return utils.SliceMap(fields, func(i int) dto.Field {
		field := fields[i]
		return dto.Field{
			Name:        field.Name,
			Description: field.Description,
			Type:        field.Type,
			Message:     field.Message,
			ConstGroup:  field.ConstGroup,
			Deps:        field.Deps,
			Position:    convertPositionToDto(field.Position),
			Deprecated:  convertDeprecatedToDto(field.Deprecated),
			Annotations: convertAnnotationsToDto(field.Annotations),
		}
	})
}

func convertDeprecatedToDto(deprecated *paasApiClient.Deprecated) *dto.Deprecated {
	if deprecated == nil {
		return nil
	}

	return &dto.Deprecated{
		Since: deprecated.Since,
	}
}
