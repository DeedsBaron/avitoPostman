package repository

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"

	"AvitoPostman/internal/models/dto"
	"AvitoPostman/internal/utils"
)

func (r Repo) UpdateFavouriteService(ctx context.Context, serviceName, methodName string, update dto.UpdateRepository) error {
	qb := utils.PgQb().Update(favouriteTable).
		Where(sq.Eq{
			"brief_method_name": methodName,
			"service_name":      serviceName,
		})

	updFieldsMap := map[string]any{}

	if update.JsonSchema != nil {
		updFieldsMap["json_schema"] = *update.JsonSchema
	}

	if update.MethodName != nil {
		updFieldsMap["brief_method_name"] = *update.MethodName
	}

	if update.Url != nil {
		var key, value string

		switch {
		case update.Url.Local != nil:
			key = "local"
			value = *update.Url.Local
		case update.Url.Staging != nil:
			key = "staging"
			value = *update.Url.Staging
		case update.Url.Prod != nil:
			key = "prod"
			value = *update.Url.Prod
		default:
			return fmt.Errorf("all urls in all envs are nil")
		}

		updFieldsMap["url"] = sq.Expr("json_set(COALESCE(url, '{}'), ?, ?)", "$."+key, value)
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
