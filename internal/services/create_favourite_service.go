package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3"

	"AvitoPostman/internal/clients/service-schema"
	"AvitoPostman/internal/models"
	"AvitoPostman/internal/models/dto"
)

const (
	schemaYamlKey = "schema.yaml"
)

func (a *App) CreateFavouriteService(serviceName string) error {
	docs, err := a.schemaCli.ListBriefMethodsByServiceName(a.ctx, serviceName)
	if err != nil {
		if errors.Is(service_schema.ErrBriefMethodsNotExist, err) {
			err = a.TryToParseApicoHandlers(serviceName)
			if err != nil {
				return fmt.Errorf("для указанного сервиса не удалось получить данные об apico ручках: %w", err)
			}

			return nil
		}
		return fmt.Errorf("schemaCli.ListBriefMethodsByServiceName: %w", err)
	}

	err = a.TryToParseApicoHandlers(serviceName)
	if err != nil {
		log.Printf("для указанного сервиса не удалось получить данные об apico ручках: %v", err)
	}

	favServices := make([]models.FavouriteService, 0, len(docs.RpcService.Methods))
	for _, method := range docs.RpcService.Methods {
		fieldNameToFieldInfo := make(map[string]models.FieldInfo)
		if method.Name == "get" {
			fmt.Printf("zalupa")
		}
		jsonSchema := dtoToString(docs.RpcService, method.In, 0, fieldNameToFieldInfo)

		favServices = append(favServices, models.FavouriteService{
			ServiceName:    serviceName,
			MethodName:     method.Name,
			JsonSchema:     jsonSchema,
			FieldsInfo:     fieldNameToFieldInfo,
			DefaultHeaders: a.makeDefaultHeaders(),
			IsApico:        false,
			MethodType:     http.MethodPost,
		})
	}

	err = a.repo.CreateFavouriteServiceBatch(a.ctx, favServices)
	if err != nil {
		return fmt.Errorf("repo.CreateFavouriteServiceBatch: %w", err)
	}

	return nil
}

func dtoToString(service dto.RpcDoc, dto string, level int, fieldNameToFieldInfo map[string]models.FieldInfo) string {
	if level > 5 {
		return "null"
	}

	res := strings.Builder{}

	res.WriteString("{")
	for _, message := range service.Messages {
		if message.Name != dto {
			continue
		}

		// found message
		for n, field := range message.Fields {
			res.WriteString(fmt.Sprintf("%q: ", field.Name))

			isArray := strings.HasPrefix(field.Type, "[]")
			isMap := strings.HasPrefix(field.Type, "map[")

			switch {
			case field.Message != nil:
				res.WriteString(dtoToString(service, *field.Message, level+1, fieldNameToFieldInfo))
			case field.Type == "string":
				res.WriteString(`""`)
			case field.Type == "int":
				res.WriteString(`0`)
			case field.Type == "datetime":
				res.WriteString(fmt.Sprintf(`"%s"`, time.Now().Format("2006-01-02T15:04:05.000Z07:00")))
			case field.Type == "bool":
				res.WriteString(`false`)
			case field.Type == "bytes":
				res.WriteString(`""`)
			case field.ConstGroup != nil:
				for _, cg := range service.ConstGroups {
					if cg.Name != *field.ConstGroup {
						continue
					}

					fieldNameToFieldInfo[field.Name] = models.FieldInfo{
						SuggestValues: makeSuggestValues(cg),
					}

					switch cg.Type {
					case "string":
						res.WriteString(`""`)
					case "int":
						res.WriteString(`0`)
					}

				}
			case isArray:
				res.WriteString(`[]`)
			case isMap:
				res.WriteString(`{}`)
			default:
				res.WriteString(`null`)
			}

			fieldType := field.Type
			if field.ConstGroup != nil {
				fieldType = *field.ConstGroup
			}

			separator := " // %s %s\n"
			if n < len(message.Fields)-1 {
				separator = ", // %s %s\n"
			}

			res.WriteString(fmt.Sprintf(separator, fieldType, field.Description))

			// в старых бриф контрактах нет typed const, можно попробовать собрать саджест таким образом
			for _, cg := range service.ConstGroups {
				if strings.Contains(strings.ToLower(field.Description), strings.ToLower(cg.Name)) {
					fieldNameToFieldInfo[field.Name] = models.FieldInfo{
						SuggestValues: makeSuggestValues(cg),
					}
				}
			}
		}
	}
	res.WriteString("}")

	return res.String()
}

func makeSuggestValues(cgValues dto.ConstGroup) any {
	switch cgValues.Type {
	case "string":
		res := make([]models.SuggestStringInfo, 0, len(cgValues.Values))
		for i := range cgValues.Values {
			if cgValues.Values[i].StringValue != nil {
				res = append(res, models.SuggestStringInfo{
					Value:       *cgValues.Values[i].StringValue,
					Description: cgValues.Values[i].Description,
				})
			}
		}

		return res
	case "int":
		res := make([]models.SuggestIntInfo, 0, len(cgValues.Values))
		for i := range cgValues.Values {
			if cgValues.Values[i].IntValue != nil {
				res = append(res, models.SuggestIntInfo{
					Value:       *cgValues.Values[i].IntValue,
					Description: fmt.Sprintf("%s %s", cgValues.Values[i].Name, cgValues.Values[i].Description),
				})
			}
		}

		return res
	default:
		log.Printf("unsupported type: %s", cgValues.Type)
	}

	return nil
}

func mergeFieldsInfo(base, additional map[string]models.FieldInfo) map[string]models.FieldInfo {
	merged := make(map[string]models.FieldInfo)

	for key, value := range base {
		merged[key] = value
	}

	for key, value := range additional {
		if _, exists := merged[key]; !exists {
			merged[key] = value
		}
	}

	return merged
}

func (a *App) makeDefaultHeaders() []models.Header {
	if a.user == nil {
		return nil
	}

	return []models.Header{
		{Name: models.HeaderNameContentType, Value: models.HeaderValueApplicationJSON},
		{Name: models.HeaderNameXSource, Value: a.user.Login},
	}
}

// with comments
//func dtoToString(service models.RpcDoc, dto string, level int) string {
//	if level > 5 {
//		return "null"
//	}
//
//	res := strings.Builder{}
//
//	res.WriteString("{\n")
//	for _, message := range service.Messages {
//		if message.Name != dto {
//			continue
//		}
//
//		// found message
//		for n, field := range message.Fields {
//			res.WriteString(fmt.Sprintf("%q: ", field.Name))
//
//			isArray := strings.HasPrefix(field.Type, "[]")
//			isMap := strings.HasPrefix(field.Type, "map[")
//
//			switch {
//			case field.Message != nil:
//				res.WriteString(dtoToString(service, *field.Message, level+1))
//			case field.Type == "string":
//				res.WriteString("\"\" // string\n")
//			case field.Type == "int":
//				res.WriteString("0 // int\n")
//			case field.Type == "datetime":
//				res.WriteString(fmt.Sprintf(`"%s // datetime\n"`, time.Now().Format(time.RFC3339)))
//			case field.Type == "bool":
//				res.WriteString("false // bool\n")
//			case field.Type == "bytes":
//				res.WriteString("\"\" // bytes\n'")
//			case field.ConstGroup != nil:
//				for _, cg := range service.ConstGroups {
//					if cg.Name != *field.ConstGroup {
//						continue
//					}
//
//					switch cg.Type {
//					case "string":
//						res.WriteString("\"\" // string\n")
//					case "int":
//						res.WriteString("0 // int\n")
//					}
//				}
//			case isArray:
//				res.WriteString("[]\n)")
//			case isMap:
//				res.WriteString("{}\n")
//			default:
//				res.WriteString("null\n")
//			}
//
//			if n < len(message.Fields)-1 {
//				res.WriteString(", ")
//			}
//		}
//	}
//	res.WriteString("}\n")
//
//	return res.String()
//}

func (a *App) TryToParseApicoHandlers(serviceName string) error {
	pathToApicoSchema, err := a.apiSchemaStorageCli.GetApicoFileMappingByServiceName(a.ctx, serviceName)
	if err != nil {
		return fmt.Errorf("apiSchemaStorageCli.GetApicoFileMappingByServiceName: %w", err)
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
			return fmt.Errorf("не удалось получить информацию из schema.yaml: %w", err)
		}

		favServices := a.parseDoc(doc, serviceName)

		if err := a.repo.CreateFavouriteServiceBatch(a.ctx, favServices); err != nil {
			return fmt.Errorf("CreateFavouriteServiceBatch: %w", err)
		}
	}

	return nil
}

func readFromURIFunc(base64Files map[string]models.ApicoSchema) openapi3.ReadFromURIFunc {
	return func(loader *openapi3.Loader, ref *url.URL) ([]byte, error) {
		path := ref.String()

		apicoSchema, exists := base64Files[path]
		if !exists {
			return nil, fmt.Errorf("file not found in memory: %s", path)
		}

		return apicoSchema.Base64File, nil
	}
}

// parseDoc extracts and resolves JSON examples for request bodies from the OpenAPI document, parses headers and params info
func (a *App) parseDoc(doc *openapi3.T, serviceName string) []models.FavouriteService {
	favServices := make([]models.FavouriteService, 0, len(doc.Paths))

	for path, pathItem := range doc.Paths {
		for method, operation := range pathItem.Operations() {
			favService := models.FavouriteService{
				ServiceName: serviceName,
				IsApico:     true,
			}

			operationKey := fmt.Sprintf("%s %s", method, path)

			favService.MethodType = method
			favService.MethodName = strings.TrimPrefix(path, "/")

			// Extract request body
			if operation.RequestBody != nil && operation.RequestBody.Value != nil {
				for mediaType, content := range operation.RequestBody.Value.Content {
					if mediaType == "application/json" {
						if path == "/web/1/abd/management/applications/partner/action/apply" {
							fmt.Printf("zalupa")
						}
						example, err := generateExample(content.Schema)
						if err != nil {
							log.Printf("Error generating request example for %s: %v", operationKey, err)
							continue
						}

						exampleJSON, err := json.MarshalIndent(example, "", "  ")
						if err != nil {
							log.Printf("Error marshaling request example for %s: %v", operationKey, err)
							continue
						}

						favService.JsonSchema = string(exampleJSON)
					}
				}
			}

			// Extract query parameters
			queryParams := make(map[string]interface{})
			headerParams := make([]models.Header, 0, len(operation.Parameters))
			for _, paramRef := range operation.Parameters {
				if paramRef.Value == nil {
					continue
				}
				param := paramRef.Value
				if param.In == "query" {
					// Handle query parameter
					defaultValue := param.Schema.Value.Default
					queryParams[param.Name] = defaultValue
					if len(param.Schema.Value.Enum) > 0 {
						queryParams[param.Name] = param.Schema.Value.Enum[0]
					}
				} else if param.In == "header" {
					// Handle header parameter
					headerParams = append(headerParams, models.Header{
						Name:  param.Name,
						Value: fmt.Sprintf("%v", param.Schema.Value.Type),
					})
				}
			}

			favService.DefaultHeaders = append(a.makeDefaultHeaders(), headerParams...)

			favServices = append(favServices, favService)
		}
	}

	return favServices
}

func generateExample(schema *openapi3.SchemaRef) (interface{}, error) {
	if schema == nil || schema.Value == nil {
		return nil, nil
	}

	schemaValue := schema.Value
	switch schemaValue.Type {
	case "object":
		result := make(map[string]interface{})
		for prop, propSchema := range schemaValue.Properties {
			propExample, err := generateExample(propSchema)
			if err != nil {
				return nil, err
			}
			result[prop] = propExample
		}
		return result, nil

	case "array":
		if schemaValue.Items != nil {
			itemExample, err := generateExample(schemaValue.Items)
			if err != nil {
				return nil, err
			}
			return []interface{}{itemExample}, nil
		}
		return []interface{}{}, nil

	case "string":
		if len(schemaValue.Enum) > 0 {
			return schemaValue.Enum[0], nil
		}
		return "", nil

	case "number":
		return 0.0, nil

	case "integer":
		return 0, nil

	case "boolean":
		return false, nil

	default:
		return nil, nil
	}
}
