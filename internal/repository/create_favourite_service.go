package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"AvitoPostman/internal/models"
	"AvitoPostman/internal/utils"
)

func (r Repo) CreateFavouriteServiceBatch(ctx context.Context, fs []models.FavouriteService) error {
	qb := utils.PgQb().Insert(favouriteTable).
		Columns("method_name",
			"service_name",
			"json_schema",
			"headers",
			"method_type",
			"is_apico",
			"fields_info")

	for i := range fs {
		headers, err := json.Marshal(fs[i].DefaultHeaders)
		if err != nil {
			return fmt.Errorf("error with headers marshaling: %w", err)
		}

		fieldsInfo, err := json.Marshal(fs[i].FieldsInfo)
		if err != nil {
			return fmt.Errorf("error with fields info marshaling: %w", err)
		}

		qb = qb.Values(fs[i].MethodName, fs[i].ServiceName, fs[i].JsonSchema,
			string(headers), fs[i].MethodType, fs[i].IsApico, string(fieldsInfo))
	}

	qb = qb.Suffix("ON CONFLICT DO NOTHING")

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("pgQb.ToSql: %w", err)
	}

	_, err = r.GetDb(ctx).ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("db.ExecContext: %w", err)
	}

	return nil
}
