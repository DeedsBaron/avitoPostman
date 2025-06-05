package repository

import (
	"context"
	"database/sql"
	"fmt"

	"cURLito/internal/models"
	"cURLito/internal/utils"

	sq "github.com/Masterminds/squirrel"
	"github.com/lib/pq"
)

func (r Repo) GetFavouriteBus(ctx context.Context, filter models.FavouriteBusFilter) (map[string]*models.FavouriteBusInfo, error) {
	qb := utils.PgQb().
		Select("bus_type",
			"topic_name",
			"description",
			"json_schema",
			"owner",
			"producers",
			"consumers",
			"is_consuming",
		).
		From(favouriteBusTable).
		OrderBy("topic_name asc")

	if filter.BusType != nil {
		qb = qb.Where(sq.Eq{
			"bus_type": *filter.BusType,
		})
	}

	if filter.IsConsuming != nil {
		qb = qb.Where(sq.Eq{
			"is_consuming": *filter.IsConsuming,
		})
	}

	query, args, err := qb.ToSql()
	if err != nil {
		return nil, fmt.Errorf("pgQb.ToSql: %w", err)
	}

	rows, err := r.GetDb(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("db.QueryContext: %w", err)
	}
	defer rows.Close()

	topicNameToFavouriteBusInfo := make(map[string]*models.FavouriteBusInfo)

	for rows.Next() {
		var busType, topicName, jsonSchema string
		var description, owner sql.NullString
		var producers, consumers pq.StringArray
		var isConsuming bool
		err := rows.Scan(&busType, &topicName, &description, &jsonSchema, &owner, &producers, &consumers, &isConsuming)
		if err != nil {
			return nil, fmt.Errorf("rows.Scan: %w", err)
		}

		_, exists := topicNameToFavouriteBusInfo[topicName]
		if !exists {
			var descr *string
			if description.Valid {
				descr = &description.String
			}

			var own *string
			if owner.Valid {
				own = &owner.String
			}

			topicNameToFavouriteBusInfo[topicName] = &models.FavouriteBusInfo{
				BusType:     busType,
				TopicName:   topicName,
				Description: descr,
				Owner:       own,
				Producers:   producers,
				Consumers:   consumers,
				Schema:      jsonSchema,
				IsConsuming: isConsuming,
			}
		}
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows.Err: %w", err)
	}

	return topicNameToFavouriteBusInfo, nil
}
