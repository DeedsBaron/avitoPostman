package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"AvitoPostman/internal/models"
	"AvitoPostman/internal/models/dto"
)

func (a *App) CreateFavouriteService(serviceName string) error {
	docs, err := a.schemaCli.ListBriefMethodsByServiceName(a.ctx, serviceName)
	if err != nil {
		return fmt.Errorf("schemaCli.ListBriefMethodsByServiceName: %w", err)
	}

	favServices := make([]models.FavouriteService, 0, len(docs.RpcService.Methods))
	for _, method := range docs.RpcService.Methods {
		jsonSchema := dtoToString(docs.RpcService, method.In, 0)

		var prettyJSON bytes.Buffer

		err := json.Indent(&prettyJSON, []byte(jsonSchema), "", "  ")
		if err != nil {
			return fmt.Errorf("json.Indent: %w", err)
		}

		favServices = append(favServices, models.FavouriteService{
			ServiceName:    serviceName,
			BriefMethod:    method.Name,
			JsonSchema:     prettyJSON.String(),
			DefaultHeaders: a.makeDefaultHeaders(),
		})
	}

	err = a.repo.CreateFavouriteServiceBatch(a.ctx, favServices)
	if err != nil {
		return fmt.Errorf("repo.CreateFavouriteServiceBatch: %w", err)
	}

	return nil
}

func dtoToString(service dto.RpcDoc, dto string, level int) string {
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
				res.WriteString(dtoToString(service, *field.Message, level+1))
			case field.Type == "string":
				res.WriteString(`""`)
			case field.Type == "int":
				res.WriteString(`0`)
			case field.Type == "datetime":
				res.WriteString(fmt.Sprintf(`"%s"`, time.Now().Format(time.RFC3339)))
			case field.Type == "bool":
				res.WriteString(`false`)
			case field.Type == "bytes":
				res.WriteString(`""`)
			case field.ConstGroup != nil:
				for _, cg := range service.ConstGroups {
					if cg.Name != *field.ConstGroup {
						continue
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

			if n < len(message.Fields)-1 {
				res.WriteString(", ")
			}
		}
	}
	res.WriteString("}")

	return res.String()
}

func (a *App) makeDefaultHeaders() []models.Header {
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
