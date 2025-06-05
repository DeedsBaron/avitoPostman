package bus_manager

import (
	"cURLito/internal/models"
	"cURLito/internal/models/dto"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
)

func (s *Service) GetTopicInfo(topicName string) (models.BusAdditionalInfo, error) {
	token, err := s.authProvider.GetToken()
	if err != nil {
		return models.BusAdditionalInfo{}, fmt.Errorf("authProvider.GetToken(): %w", err)
	}

	databusParticipantsInfo, err := s.paasApiClient.GetDatabusParticipantsInfo(s.ctx, token, topicName)
	if err != nil {
		return models.BusAdditionalInfo{}, fmt.Errorf("paasApiClient.GetDatabusParticipantsInfo: %w", err)
	}

	if databusParticipantsInfo.Owner == nil {
		return models.BusAdditionalInfo{}, fmt.Errorf("schema owner does not exist")
	}

	schemaOwner, ownerConsumer := databusParticipantsInfo.Owner.ServiceName, databusParticipantsInfo.Owner.IsConsumer

	docs, err := s.paasApiClient.ListBriefMethodsByServiceName(s.ctx, token, schemaOwner)
	if err != nil {
		return models.BusAdditionalInfo{}, fmt.Errorf("paasApiClient.ListBriefMethodsByServiceName: %w", err)
	}

	var resultSchema dto.SchemaDoc

	if ownerConsumer {
		for _, schemaDoc := range docs.BusConsume {
			if schemaDoc.Name == topicName {
				resultSchema = schemaDoc
				break
			}
		}
	} else {
		for _, schemaDoc := range docs.BusProduce {
			if schemaDoc.Name == topicName {
				resultSchema = schemaDoc
				break
			}
		}
	}

	var owner *models.GetBriefSchemaInfo
	if databusParticipantsInfo.Owner != nil {
		owner = &models.GetBriefSchemaInfo{
			ServiceName: schemaOwner,
			Owner:       true,
		}
	}

	var producers []models.GetBriefSchemaInfo
	for _, producer := range databusParticipantsInfo.Producers {
		producers = append(producers, models.GetBriefSchemaInfo{
			ServiceName: producer.ServiceName,
			Owner:       false,
		})
	}

	var consumers []models.GetBriefSchemaInfo
	for _, consumer := range databusParticipantsInfo.Consumers {
		consumers = append(consumers, models.GetBriefSchemaInfo{
			ServiceName: consumer.ServiceName,
			Owner:       false,
		})
	}

	fieldNameToFieldInfo := make(map[string]models.FieldInfo)
	if len(resultSchema.Messages) == 0 {
		return models.BusAdditionalInfo{}, errors.New("empty messages")
	}

	jsonSchema := dtoToString(resultSchema, resultSchema.Messages[0].Name, 0, fieldNameToFieldInfo, false)

	return models.BusAdditionalInfo{
		Owner:     owner,
		Producers: producers,
		Consumers: consumers,
		Schema:    jsonSchema,
	}, nil
}

func dtoToString(service dto.SchemaDoc, dto string, level int, fieldNameToFieldInfo map[string]models.FieldInfo, isStructArray bool) string {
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
