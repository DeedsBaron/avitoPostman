package http_manager

import (
	"cURLito/internal/models"
	"errors"
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"

	"cURLito/internal/models/dto"
)

func (s *Service) SyncJsonSchemaForMethod(serviceName, methodName string) (string, error) {
	token, err := s.authProvider.GetToken()
	if err != nil {
		return "", fmt.Errorf("не удалось получить токен: %w", err)
	}

	docs, err := s.paasApiClient.ListBriefMethodsByServiceName(s.ctx, token, serviceName)
	if err != nil {
		return "", fmt.Errorf("schemaCli.ListBriefMethodsByServiceName: %w", err)
	}

	if docs.RpcService == nil {
		jsonSchema, err := s.SyncJsonForApicoHandler(serviceName, methodName)
		if err != nil {
			return "", fmt.Errorf("для указанного сервиса не удалось получить данные об apico ручках: %w", err)
		}

		return jsonSchema, nil
	} else {
		for _, method := range docs.RpcService.Methods {
			if method.Name == methodName {
				fieldsInfo := make(map[string]models.FieldInfo)
				jsonSchema := dtoToString(*docs.RpcService, method.In, 0, fieldsInfo, false)

				err = s.repo.UpdateFavouriteService(s.ctx, serviceName, methodName, dto.UpdateRepository{
					JsonSchema: &jsonSchema,
					FieldInfo:  fieldsInfo,
				})
				if err != nil {
					return "", fmt.Errorf("repo.UpdateFavouriteService: %w", err)
				}

				return jsonSchema, nil
			}
		}
	}

	return "", errors.New(fmt.Sprintf("method %s for service %s not found", methodName, serviceName))
}

func (s *Service) SyncJsonForApicoHandler(serviceName, methodName string) (string, error) {
	pathToApicoSchema, err := s.apiSchemaStorageCli.GetApicoFileMappingByServiceName(s.ctx, serviceName)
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

		// нас интересует только содержимое schems.yaml, тк именно там указаны все пути, все $ref будут подтянуты именно
		// в этот файлик
		doc, err := loader.LoadFromFile(k)
		if err != nil {
			return "", fmt.Errorf("не удалось получить информацию из schems.yaml: %w", err)
		}

		favServices := s.parseDoc(doc, serviceName)
		for _, fav := range favServices {
			if fav.MethodName == methodName {
				err = s.repo.UpdateFavouriteService(s.ctx, serviceName, methodName, dto.UpdateRepository{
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
