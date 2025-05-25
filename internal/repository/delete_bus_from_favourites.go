package repository

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"

	"cURLito/internal/utils"
)

func (r Repo) DeleteBusFromFavourites(ctx context.Context, busType, topicName string) error {
	qb := utils.PgQb().Delete(favouriteBusTable).
		Where(sq.Eq{
			"bus_type":   busType,
			"topic_name": topicName,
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
