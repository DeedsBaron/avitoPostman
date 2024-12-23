package service_schema

import (
	"context"
	"errors"
	"fmt"

	schemaClient "AvitoPostman/internal/generated/rpc/clients/service_schema"
	"AvitoPostman/internal/models/dto"
	"AvitoPostman/internal/utils"
)

var ErrBriefMethodsNotExist = errors.New("для указанного сервиса бриф схема не существует")

type Client struct {
	client schemaClient.Client
}

func New(client schemaClient.Client) *Client {
	return &Client{client: client}
}

func (c *Client) ListBriefMethodsByServiceName(ctx context.Context, serviceName string) (dto.Docs, error) {
	resp, err := c.client.Docs(ctx, &schemaClient.ServiceName{
		ServiceName: serviceName,
	})
	if err != nil {
		return dto.Docs{}, fmt.Errorf("failed to get services list: %w", err)
	}

	if resp == nil {
		return dto.Docs{}, fmt.Errorf("resp is nil")
	}

	if resp.Error != nil {
		switch *resp.Error {
		case schemaClient.DocumentErrorCodes_NOT_FOUND:
			return dto.Docs{}, fmt.Errorf("docs for service: %s not found", serviceName)
		default:
			return dto.Docs{}, fmt.Errorf("unkknown error for service: %s", serviceName)
		}
	}

	if resp.Docs == nil || resp.Docs.RpcService == nil {
		return dto.Docs{}, ErrBriefMethodsNotExist
	}

	return convertDocsToDto(resp.Docs), nil
}

func convertDocsToDto(docs *schemaClient.Docs) dto.Docs {
	var rpcService dto.RpcDoc
	if docs.RpcService != nil {
		rpcService = convertRpcDocToDto(docs.RpcService, docs.FilesIndex)
	}
	return dto.Docs{
		RpcService: rpcService,
	}
}

func convertRpcDocToDto(rpcDoc *schemaClient.RpcDoc, fileIndex map[int64]string) dto.RpcDoc {
	return dto.RpcDoc{
		Name:        utils.ExtractServiceName(rpcDoc.Name),
		Methods:     convertMethodToDto(rpcDoc.Methods, fileIndex),
		Messages:    convertMessagesToDto(rpcDoc.Messages, fileIndex),
		ConstGroups: convertConstGroupToDto(rpcDoc.ConstGroups, fileIndex),
	}
}

func convertMethodToDto(methods []schemaClient.Method, fileIndex map[int64]string) []dto.Method {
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
			Position:    convertPositionToDto(method.Position, fileIndex),
			Deprecated:  convertDeprecatedToDto(method.Deprecated),
			Annotations: convertAnnotationsToDto(method.Annotations),
		}
	})
}

func convertPositionToDto(position schemaClient.Position, fileIndex map[int64]string) dto.Position {
	return dto.Position{
		Line: position.Line,
		File: fileIndex[position.File],
	}
}

func convertAnnotationsToDto(annotations []schemaClient.Annotation) []dto.Annotation {
	return utils.SliceMap(annotations, func(i int) dto.Annotation {
		return dto.Annotation(annotations[i])
	})
}

func convertMessagesToDto(messages []schemaClient.Message, fileIndex map[int64]string) []dto.Message {
	return utils.SliceMap(messages, func(i int) dto.Message {
		msg := messages[i]
		return dto.Message{
			Name:        msg.Name,
			Fields:      convertFieldsToDto(msg.Fields, fileIndex),
			Position:    convertPositionToDto(msg.Position, fileIndex),
			Annotations: convertAnnotationsToDto(msg.Annotations),
		}
	})
}

func convertConstGroupToDto(constGroup []schemaClient.ConstGroup, fileIndex map[int64]string) []dto.ConstGroup {
	return utils.SliceMap(constGroup, func(i int) dto.ConstGroup {
		constant := constGroup[i]
		return dto.ConstGroup{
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

func convertConstGroupValuesToDto(values []schemaClient.ConstValue, fileIndex map[int64]string) []dto.ConstValue {
	return utils.SliceMap(values, func(i int) dto.ConstValue {
		val := values[i]
		return dto.ConstValue{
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

func convertFieldsToDto(fields []schemaClient.Field, fileIndex map[int64]string) []dto.Field {
	return utils.SliceMap(fields, func(i int) dto.Field {
		field := fields[i]
		return dto.Field{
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

func convertDeprecatedToDto(deprecated *schemaClient.Deprecated) *dto.Deprecated {
	if deprecated == nil {
		return nil
	}

	return &dto.Deprecated{
		Since: deprecated.Since,
	}
}
