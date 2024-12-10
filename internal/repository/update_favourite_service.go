package repository

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"

	"AvitoPostman/internal/models/dto"
	"AvitoPostman/internal/utils"
)

func (r Repo) UpdateFavouriteService(ctx context.Context, methodName string, update dto.UpdateRepository) error {
	qb := utils.PgQb().Update(favouriteTable).
		Where(sq.Eq{
			"brief_method_name": methodName,
		})

	updFieldsMap := map[string]any{}

	if update.JsonSchema != nil {
		updFieldsMap["json_schema"] = *update.JsonSchema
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
