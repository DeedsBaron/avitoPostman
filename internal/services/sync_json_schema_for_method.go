package services

import (
	"errors"
	"fmt"

	"AvitoPostman/internal/models"
	"AvitoPostman/internal/models/dto"
)

func (a *App) SyncJsonSchemaForMethod(serviceName, methodName string) (string, error) {
	docs, err := a.schemaCli.ListBriefMethodsByServiceName(a.ctx, serviceName)
	if err != nil {
		return "", fmt.Errorf("schemaCli.ListBriefMethodsByServiceName: %w", err)
	}

	for _, method := range docs.RpcService.Methods {
		if method.Name == methodName {
			fieldsInfo := make(map[string]models.FieldInfo)
			jsonSchema := dtoToString(docs.RpcService, method.In, 0, fieldsInfo)

			err = a.repo.UpdateFavouriteService(a.ctx, serviceName, methodName, dto.UpdateRepository{
				JsonSchema: &jsonSchema,
				FieldInfo:  fieldsInfo,
			})
			if err != nil {
				return "", fmt.Errorf("repo.UpdateFavouriteService: %w", err)
			}

			return jsonSchema, nil
		}
	}

	return "", errors.New(fmt.Sprintf("method %s for service %s not found", methodName, serviceName))
}
