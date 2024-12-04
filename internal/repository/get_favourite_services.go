package repository

import (
	"context"
	"fmt"

	"AvitoPostman/internal/models"
	"AvitoPostman/internal/utils"
)

func (r Repo) GetFavouriteServices(ctx context.Context) ([]models.Service, error) {
	qb := utils.PgQb().
		Select("brief_method_name", "service_name", "json_schema").
		From(favouriteTable)

	query, args, err := qb.ToSql()
	if err != nil {
		return nil, fmt.Errorf("pgQb.ToSql: %w", err)
	}

	rows, err := r.GetDb(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("db.QueryContext: %w", err)
	}
	defer rows.Close()

	// Map to store services and their methods
	services := make(map[string]*models.Service)

	// Loop through the rows and map them to services and methods
	for rows.Next() {
		var methodName, serviceName, jsonSchema string
		err := rows.Scan(&methodName, &serviceName, &jsonSchema)
		if err != nil {
			return nil, fmt.Errorf("rows.Scan: %w", err)
		}

		service, exists := services[serviceName]
		if !exists {
			service = &models.Service{Name: serviceName}
			services[serviceName] = service
		}

		service.Methods = append(service.Methods, models.BriefMethods{
			Name:       methodName,
			JsonSchema: jsonSchema,
		})
	}

	// Handle potential errors from rows iteration
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows.Err: %w", err)
	}

	// Convert the map to a slice for easier usage or display
	var serviceList []models.Service
	for _, service := range services {
		serviceList = append(serviceList, *service)
	}

	return serviceList, nil
}
