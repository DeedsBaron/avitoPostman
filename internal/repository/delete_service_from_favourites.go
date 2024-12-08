package repository

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"

	"AvitoPostman/internal/utils"
)

func (r Repo) DeleteServiceFromFavourites(ctx context.Context, serviceName string) error {
	qb := utils.PgQb().Delete(favouriteTable).
		Where(sq.Eq{
			"service_name": serviceName,
		})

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
