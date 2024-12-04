package repository

import (
	"context"
	"fmt"

	"AvitoPostman/internal/utils"
)

func (r Repo) GetFavouriteServicesGroupedByServiceName(ctx context.Context) (map[string]struct{}, error) {
	qb := utils.PgQb().Select("service_name").
		From(favouriteTable).
		GroupBy("service_name")

	query, args, err := qb.ToSql()
	if err != nil {
		return nil, fmt.Errorf("pgQb.ToSql: %w", err)
	}

	rows, err := r.GetDb(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("db.QueryContext: %w", err)
	}

	defer rows.Close()

	servicesNames := make(map[string]struct{})

	for rows.Next() {
		var serviceName string
		err := rows.Scan(&serviceName)
		if err != nil {
			return nil, fmt.Errorf("rows.Scan: %w", err)
		}

		servicesNames[serviceName] = struct{}{}
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows.Err: %w", err)
	}

	return servicesNames, nil
}
