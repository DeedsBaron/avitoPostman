package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"cURLito/internal/models"
	"cURLito/internal/utils"
)

func (r Repo) GetFavouriteServices(ctx context.Context) ([]models.Service, error) {
	qb := utils.PgQb().
		Select("method_name",
			"service_name",
			"json_schema",
			"headers",
			"url",
			"method_type",
			"is_apico",
			"fields_info",
			"env").
		From(favouriteTable).
		OrderBy("service_name")

	query, args, err := qb.ToSql()
	if err != nil {
		return nil, fmt.Errorf("pgQb.ToSql: %w", err)
	}

	rows, err := r.GetDb(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("db.QueryContext: %w", err)
	}
	defer rows.Close()

	services := make(map[string]*models.Service)

	for rows.Next() {
		var methodName, serviceName, jsonSchema, rawHeaders, methodType string
		var isApico bool
		var rawUrl, rawFieldsInfo, env sql.NullString
		err := rows.Scan(&methodName, &serviceName, &jsonSchema,
			&rawHeaders, &rawUrl, &methodType, &isApico, &rawFieldsInfo, &env)
		if err != nil {
			return nil, fmt.Errorf("rows.Scan: %w", err)
		}

		service, exists := services[serviceName]
		if !exists {
			service = &models.Service{Name: serviceName}
			services[serviceName] = service
		}

		var headers []models.Header
		err = json.Unmarshal([]byte(rawHeaders), &headers)
		if err != nil {
			return nil, fmt.Errorf("json.Unmarshal: %w", err)
		}

		var url models.Url

		if rawUrl.Valid {
			err = json.Unmarshal([]byte(rawUrl.String), &url)
			if err != nil {
				return nil, fmt.Errorf("json.Unmarshal: %w", err)
			}
		}

		var fieldsInfo map[string]models.FieldInfo
		if rawFieldsInfo.Valid {
			err = json.Unmarshal([]byte(rawFieldsInfo.String), &fieldsInfo)
			if err != nil {
				return nil, fmt.Errorf("json.Unmarshal: %w", err)
			}
		}

		service.Methods = append(service.Methods, models.Methods{
			Name:       methodName,
			FieldsInfo: fieldsInfo,
			JsonSchema: jsonSchema,
			Headers:    headers,
			Url:        &url,
			MethodType: methodType,
			IsApico:    isApico,
			Env:        utils.NullStringToString(env),
		})
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows.Err: %w", err)
	}

	var serviceList []models.Service
	for _, service := range services {
		serviceList = append(serviceList, *service)
	}

	return serviceList, nil
}
