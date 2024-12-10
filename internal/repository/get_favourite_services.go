package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"AvitoPostman/internal/models"
	"AvitoPostman/internal/utils"
)

func (r Repo) GetFavouriteServices(ctx context.Context) ([]models.Service, error) {
	qb := utils.PgQb().
		Select("brief_method_name", "service_name", "json_schema", "headers").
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
		var methodName, serviceName, jsonSchema, rawHeaders string
		err := rows.Scan(&methodName, &serviceName, &jsonSchema, &rawHeaders)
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

		service.Methods = append(service.Methods, models.BriefMethods{
			Name:       methodName,
			JsonSchema: jsonSchema,
			Headers:    headers,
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
