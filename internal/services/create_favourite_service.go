package services

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3"

	"cURLito/internal/clients/paas-api"
	"cURLito/internal/models"
	"cURLito/internal/models/dto"
)

const (
	schemaYamlKey  = "schema.yaml"
	infoMethodName = "_info"
	jaegerPrefix   = "curlito-"
)

func (a *App) CreateFavouriteService(serviceName string) error {
	token, err := a.GetToken()
	if err != nil {
		return fmt.Errorf("не удалось получить токен: %w", err)
	}

	docs, err := a.paasApiClient.ListBriefMethodsByServiceName(a.ctx, token, serviceName)
	if err != nil {
		if errors.Is(paas_api.ErrBriefMethodsNotExist, err) {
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

		jsonSchema := dtoToString(docs.RpcService, method.In, 0, fieldNameToFieldInfo, false)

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

	favServices = append(favServices, models.FavouriteService{
		ServiceName:    serviceName,
		MethodName:     infoMethodName,
		JsonSchema:     "",
		FieldsInfo:     nil,
		DefaultHeaders: a.makeDefaultHeaders(),
		IsApico:        false,
		MethodType:     http.MethodPost,
	})

	err = a.repo.CreateFavouriteServiceBatch(a.ctx, favServices)
	if err != nil {
		return fmt.Errorf("repo.CreateFavouriteServiceBatch: %w", err)
	}

	return nil
}

func dtoToString(service dto.RpcDoc, dto string, level int, fieldNameToFieldInfo map[string]models.FieldInfo, isStructArray bool) string {
	if level > 5 {
		return "null"
	}

	res := strings.Builder{}

	if isStructArray {
		res.WriteString("[{")
	} else {
		res.WriteString("{")
	}
	for _, message := range service.Messages {
		if message.Name != dto {
			continue
		}

		// found message
		for n, field := range message.Fields {
			res.WriteString(fmt.Sprintf("%q: ", field.Name))

			isArray := strings.HasPrefix(field.Type, "[]") || strings.HasPrefix(field.Type, "*[]")
			isMap := strings.HasPrefix(field.Type, "map[")

			switch {
			case field.Message != nil:
				res.WriteString(dtoToString(service, *field.Message, level+1, fieldNameToFieldInfo, isArray))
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

					switch {
					case isArray:
						res.WriteString(`[""]`)
					case cg.Type == "string":
						res.WriteString(`""`)
					case cg.Type == "int":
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

			separator := " // %s %s\n"
			if n < len(message.Fields)-1 {
				separator = ", // %s %s\n"
			}

			res.WriteString(fmt.Sprintf(separator, field.Type, field.Description))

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
	if isStructArray {
		res.WriteString("}]")
	} else {
		res.WriteString("}")
	}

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

func (a *App) makeDefaultHeaders() []models.Header {
	if a.user == nil {
		return nil
	}

	return []models.Header{
		{Name: models.HeaderNameContentType, Value: models.HeaderValueApplicationJSON},
		{Name: models.HeaderNameXSource, Value: a.user.Login},
		{Name: models.HeaderNameJaegerDebugID, Value: jaegerPrefix + a.user.Login},
	}
}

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

		favServices = append(favServices, models.FavouriteService{
			ServiceName:    serviceName,
			MethodName:     infoMethodName,
			JsonSchema:     "",
			FieldsInfo:     nil,
			DefaultHeaders: a.makeDefaultHeaders(),
			IsApico:        true,
			MethodType:     http.MethodPost,
		})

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

			favService.MethodType = method
			favService.MethodName = strings.TrimPrefix(path, "/")

			// Extract request body
			if operation.RequestBody != nil && operation.RequestBody.Value != nil {
				for mediaType, content := range operation.RequestBody.Value.Content {
					if mediaType == "application/json" {
						fieldNameToFieldInfo := make(map[string]models.FieldInfo)
						example := test(content.Schema, 0, fieldNameToFieldInfo)

						favService.JsonSchema = example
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

func BuildJSONFromSchema(schemaRef *openapi3.SchemaRef) (string, error) {
	if schemaRef == nil || schemaRef.Value == nil {
		return "", fmt.Errorf("schemaRef or its value is nil")
	}
	var builder string
	if err := writeSchema(&builder, schemaRef.Value); err != nil {
		return "", err
	}
	return builder, nil
}

func writeSchema(builder *string, schema *openapi3.Schema) error {
	*builder += "{"

	if schema.Type == "object" && len(schema.Properties) > 0 {
		//propCount := len(schema.Properties)
		//currentIndex := 0

		for propName, propSchema := range schema.Properties {
			//currentIndex++
			*builder += fmt.Sprintf("\"%s\":", propName)
			if propSchema.Value.Type == "object" || propSchema.Value.Type == "array" {
				if err := writeSchema(builder, propSchema.Value); err != nil {
					return err
				}
			} else {
				*builder += makeValue(propSchema)
			}
		}
	}

	if schema.Type == "array" && schema.Items != nil {
		if schema.Items.Value.Type == "object" || schema.Items.Value.Type == "array" {
			// Recursively handle nested schemas
			if err := writeSchema(builder, schema.Items.Value); err != nil {
				return err
			}
		} else {
			*builder += makeValue(schema.Items)
		}
	}

	*builder += "}"
	return nil
}

func makeValue(propSchema *openapi3.SchemaRef) string {
	switch propSchema.Value.Type {
	case "string":
		if len(propSchema.Value.Enum) > 0 {
			return fmt.Sprintf("%v, ", propSchema.Value.Enum[0]) + makeComment(propSchema)
		}

		return fmt.Sprintf(`"", `) + makeComment(propSchema)
	case "number":
		return fmt.Sprintf(`0.0, `) + makeComment(propSchema)
	case "integer":
		return fmt.Sprintf(`0, `) + makeComment(propSchema)
	case "boolean":
		return fmt.Sprintf(`false, `) + makeComment(propSchema)
	default:
		return fmt.Sprintf(`"", `) + makeComment(propSchema)
	}
}

func makeComment(propSchema *openapi3.SchemaRef) string {
	return fmt.Sprintf("// %s%s %s\n", isNullable(propSchema), propSchema.Value.Type, propSchema.Value.Description)
}

func isNullable(propSchema *openapi3.SchemaRef) string {
	if propSchema.Value.Nullable {
		return "*"
	}

	return ""
}

func test(schema *openapi3.SchemaRef, level int, fieldNameToFieldInfo map[string]models.FieldInfo) string {
	if schema == nil || schema.Value == nil || schema.Value.Properties == nil {
		return ""
	}

	if level > 5 {
		return "null"
	}

	res := strings.Builder{}

	res.WriteString("{")

	countProps := 0

	for propName, propSchema := range schema.Value.Properties {
		res.WriteString(fmt.Sprintf("%q: ", propName))

		isArray := propSchema.Value.Type == "array"
		isMap := propSchema.Value.Type == "object"

		switch {
		case propSchema.Value.Type == "object":
			res.WriteString(test(propSchema, level+1, fieldNameToFieldInfo))
		case propSchema.Value.Type == "string":
			res.WriteString(`""`)
		case propSchema.Value.Type == "number":
			res.WriteString(`0.0`)
		case propSchema.Value.Type == "boolean":
			res.WriteString(`false`)
		case propSchema.Value.Type == "integer":
			res.WriteString(`0`)
		case isArray:
			res.WriteString(`[]`)
		case isMap:
			res.WriteString(`{}`)
		default:
			res.WriteString(`null`)
		}

		separator := " // %s %s\n"
		if countProps < len(schema.Value.Properties)-1 {
			separator = ", // %s %s\n"
		}

		valueType := propSchema.Value.Type
		if isArray && propSchema.Value.Items != nil {
			valueType = fmt.Sprintf("%s[]%s", isNullable(propSchema), propSchema.Value.Items.Value.Type)
		}

		if isMap {
			parts := strings.Split(propSchema.Ref, "/")
			if len(parts) > 0 {
				valueType = fmt.Sprintf("%s%s %s", isNullable(propSchema), parts[len(parts)-1], propSchema.Value.Description)
			} else {
				valueType = fmt.Sprintf("%s%s %s", isNullable(propSchema), propSchema.Value.Type, propSchema.Value.Description)
			}
		}

		res.WriteString(fmt.Sprintf(separator, valueType, propSchema.Value.Description))

		//// в старых бриф контрактах нет typed const, можно попробовать собрать саджест таким образом
		//for _, cg := range service.ConstGroups {
		//	if strings.Contains(strings.ToLower(field.Description), strings.ToLower(cg.Name)) {
		//		fieldNameToFieldInfo[field.Name] = models.FieldInfo{
		//			SuggestValues: makeSuggestValues(cg),
		//		}
		//	}
		//}
		countProps++
	}
	res.WriteString("}")

	return res.String()
}
