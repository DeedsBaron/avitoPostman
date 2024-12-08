package repository

import (
	"context"
	"fmt"

	"AvitoPostman/internal/models"
	"AvitoPostman/internal/utils"
)

func (r Repo) CreateFavouriteServiceBatch(ctx context.Context, fs []models.FavouriteService) error {
	qb := utils.PgQb().Insert(favouriteTable).
		Columns("brief_method_name", "service_name", "json_schema")

	for i := range fs {
		qb = qb.Values(fs[i].BriefMethod, fs[i].ServiceName, fs[i].JsonSchema)
	}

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
