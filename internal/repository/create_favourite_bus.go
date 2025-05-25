package repository

import (
	"context"
	"fmt"

	"cURLito/internal/models"
	"cURLito/internal/utils"
	"github.com/lib/pq"
)

func (r Repo) CreateFavouriteBus(ctx context.Context, fs []models.FavouriteBusInfo) error {
	qb := utils.PgQb().Insert(favouriteBusTable).
		Columns("bus_type",
			"topic_name",
			"description",
			"owner",
			"producers",
			"consumers",
			"json_schema",
		)

	for i := range fs {
		qb = qb.Values(fs[i].BusType, fs[i].TopicName, fs[i].Description,
			fs[i].Owner, pq.Array(fs[i].Producers), pq.Array(fs[i].Consumers), fs[i].Schema)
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
