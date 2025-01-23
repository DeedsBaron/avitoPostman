package services

import (
	"errors"
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"

	"AvitoPostman/internal/clients/paas-api"
	"AvitoPostman/internal/models"
	"AvitoPostman/internal/models/dto"
)

func (a *App) SyncJsonSchemaForMethod(serviceName, methodName string) (string, error) {
	token, err := a.GetToken()
	if err != nil {
		return "", fmt.Errorf("не удалось получить токен: %w", err)
	}

	docs, err := a.paasApiClient.ListBriefMethodsByServiceName(a.ctx, token, serviceName)
	if err != nil {
		if errors.Is(paas_api.ErrBriefMethodsNotExist, err) {
			jsonSchema, err := a.SyncJsonForApicoHandler(serviceName, methodName)
			if err != nil {
				return "", fmt.Errorf("для указанного сервиса не удалось получить данные об apico ручках: %w", err)
			}

			return jsonSchema, nil
		}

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

func (a *App) SyncJsonForApicoHandler(serviceName, methodName string) (string, error) {
	pathToApicoSchema, err := a.apiSchemaStorageCli.GetApicoFileMappingByServiceName(a.ctx, serviceName)
	if err != nil {
		return "", fmt.Errorf("apiSchemaStorageCli.GetApicoFileMappingByServiceName: %w", err)
	}

	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true

	// устанавливаем кастомную рид функцию для того, чтобы все $ref в файликах могли быть зарезолвлены
	loader.ReadFromURIFunc = readFromURIFunc(pathToApicoSchema)

	// проходимся по всем путям
	for k, _ := range pathToApicoSchema {
		if k != "/"+schemaYamlKey {
			continue
		}

		// нас интересует только содержимое schema.yaml, тк именно там указаны все пути, все $ref будут подтянуты именно
		// в этот файлик
		doc, err := loader.LoadFromFile(k)
		if err != nil {
			return "", fmt.Errorf("не удалось получить информацию из schema.yaml: %w", err)
		}

		favServices := a.parseDoc(doc, serviceName)
		for _, fav := range favServices {
			if fav.MethodName == methodName {
				err = a.repo.UpdateFavouriteService(a.ctx, serviceName, methodName, dto.UpdateRepository{
					JsonSchema: &fav.JsonSchema,
				})

				if err != nil {
					return "", fmt.Errorf("repo.UpdateFavouriteService: %w", err)
				}

				return fav.JsonSchema, nil
			}
		}
	}

	return "", errors.New("existing handler not found after apico parse")
}
