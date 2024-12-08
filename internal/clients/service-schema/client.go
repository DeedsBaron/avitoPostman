package atlas

import (
	"context"
	"fmt"

	schemaClient "AvitoPostman/internal/generated/rpc/clients/service_schema"
	"AvitoPostman/internal/models"
	"AvitoPostman/internal/utils"
)

type Client struct {
	client schemaClient.Client
}

func New(client schemaClient.Client) *Client {
	return &Client{client: client}
}

func (c *Client) ListBriefMethodsByServiceName(ctx context.Context, serviceName string) (models.Docs, error) {
	resp, err := c.client.Docs(ctx, &schemaClient.ServiceName{
		ServiceName: serviceName,
	})
	if err != nil {
		return models.Docs{}, fmt.Errorf("failed to get services list: %w", err)
	}

	if resp == nil {
		return models.Docs{}, fmt.Errorf("resp is nil")
	}

	if resp.Error != nil {
		switch *resp.Error {
		case schemaClient.DocumentErrorCodes_NOT_FOUND:
			return models.Docs{}, fmt.Errorf("docs for service: %s not found", serviceName)
		default:
			return models.Docs{}, fmt.Errorf("unkknown error for service: %s", serviceName)
		}
	}

	if resp.Docs == nil {
		return models.Docs{}, fmt.Errorf("для указанного сервиса бриф схема не существует")
	}

	if resp.Docs.RpcService == nil {
		return models.Docs{}, fmt.Errorf("resp.Docs.RpcService is nil")
	}

	return convertDocsToDto(resp.Docs), nil
}

func convertDocsToDto(docs *schemaClient.Docs) models.Docs {
	var rpcService models.RpcDoc
	if docs.RpcService != nil {
		rpcService = convertRpcDocToDto(docs.RpcService, docs.FilesIndex)
	}
	return models.Docs{
		RpcService: rpcService,
	}
}

func convertRpcDocToDto(rpcDoc *schemaClient.RpcDoc, fileIndex map[int64]string) models.RpcDoc {
	return models.RpcDoc{
		Name:        utils.ExtractServiceName(rpcDoc.Name),
		Methods:     convertMethodToDto(rpcDoc.Methods, fileIndex),
		Messages:    convertMessagesToDto(rpcDoc.Messages, fileIndex),
		ConstGroups: convertConstGroupToDto(rpcDoc.ConstGroups, fileIndex),
	}
}

func convertMethodToDto(methods []schemaClient.Method, fileIndex map[int64]string) []models.Method {
	return utils.SliceMap(methods, func(i int) models.Method {
		method := methods[i]
		return models.Method{
			Idempotent:  method.Idempotent,
			Name:        method.Name,
			Description: method.Description,
			In:          method.In,
			Out:         method.Out,
			Err:         method.Err,
			Deps:        method.Deps,
			Position:    convertPositionToDto(method.Position, fileIndex),
			Deprecated:  convertDeprecatedToDto(method.Deprecated),
			Annotations: convertAnnotationsToDto(method.Annotations),
		}
	})
}

func convertPositionToDto(position schemaClient.Position, fileIndex map[int64]string) models.Position {
	return models.Position{
		Line: position.Line,
		File: fileIndex[position.File],
	}
}

func convertAnnotationsToDto(annotations []schemaClient.Annotation) []models.Annotation {
	return utils.SliceMap(annotations, func(i int) models.Annotation {
		return models.Annotation(annotations[i])
	})
}

func convertMessagesToDto(messages []schemaClient.Message, fileIndex map[int64]string) []models.Message {
	return utils.SliceMap(messages, func(i int) models.Message {
		msg := messages[i]
		return models.Message{
			Name:        msg.Name,
			Fields:      convertFieldsToDto(msg.Fields, fileIndex),
			Position:    convertPositionToDto(msg.Position, fileIndex),
			Annotations: convertAnnotationsToDto(msg.Annotations),
		}
	})
}

func convertConstGroupToDto(constGroup []schemaClient.ConstGroup, fileIndex map[int64]string) []models.ConstGroup {
	return utils.SliceMap(constGroup, func(i int) models.ConstGroup {
		constant := constGroup[i]
		return models.ConstGroup{
			Name:        constant.Name,
			Type:        constant.Type,
			Typed:       constant.Typed,
			Deps:        constant.Deps,
			Values:      convertConstGroupValuesToDto(constant.Values, fileIndex),
			Position:    convertPositionToDto(constant.Position, fileIndex),
			Annotations: convertAnnotationsToDto(constant.Annotations),
		}
	})
}

func convertConstGroupValuesToDto(values []schemaClient.ConstValue, fileIndex map[int64]string) []models.ConstValue {
	return utils.SliceMap(values, func(i int) models.ConstValue {
		val := values[i]
		return models.ConstValue{
			Name:        val.Name,
			Description: val.Description,
			IntValue:    val.IntValue,
			StringValue: val.StringValue,
			Deps:        val.Deps,
			Position:    convertPositionToDto(val.Position, fileIndex),
			Deprecated:  convertDeprecatedToDto(val.Deprecated),
			Annotations: convertAnnotationsToDto(val.Annotations),
		}
	})
}

func convertFieldsToDto(fields []schemaClient.Field, fileIndex map[int64]string) []models.Field {
	return utils.SliceMap(fields, func(i int) models.Field {
		field := fields[i]
		return models.Field{
			Name:        field.Name,
			Description: field.Description,
			Type:        field.Type,
			Message:     field.Message,
			ConstGroup:  field.ConstGroup,
			Deps:        field.Deps,
			Position:    convertPositionToDto(field.Position, fileIndex),
			Deprecated:  convertDeprecatedToDto(field.Deprecated),
			Annotations: convertAnnotationsToDto(field.Annotations),
		}
	})
}

func convertDeprecatedToDto(deprecated *schemaClient.Deprecated) *models.Deprecated {
	if deprecated == nil {
		return nil
	}

	return &models.Deprecated{
		Since: deprecated.Since,
	}
}
