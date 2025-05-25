package repository

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"

	"cURLito/internal/models/dto"
	"cURLito/internal/utils"
)

func (r Repo) UpdateFavouriteBus(ctx context.Context, topicName, busType string, update dto.UpdateBus) error {
	qb := utils.PgQb().Update(favouriteBusTable).
		Where(sq.Eq{
			"topic_name": topicName,
			"bus_type":   busType,
		})

	updFieldsMap := map[string]any{}

	if update.JsonSchema != nil {
		updFieldsMap["json_schema"] = *update.JsonSchema
	}

	if update.Env != nil {
		updFieldsMap["env"] = *update.Env
	}

	qb = qb.SetMap(updFieldsMap)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("toSql: %w", err)
	}

	_, err = r.GetDb(ctx).ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("db.ExecContext: %w", err)
	}

	return nil
}
