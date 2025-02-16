package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"cURLito/internal/models"
	"cURLito/internal/utils"
)

func (r Repo) CreateHistory(ctx context.Context, request models.HttpRequest, response models.HttpResponse) error {
	qb := utils.PgQb().Insert(historyTable).
		Columns("method_name",
			"service_name",
			"json_schema",
			"headers",
			"method_type",
			"is_apico",
			"fields_info",
			"created_at",
			"env",
			"url",
			"response_json_schema",
			"response_status_code",
			"response_time")

	headers, err := json.Marshal(request.Headers)
	if err != nil {
		return fmt.Errorf("error with headers marshaling: %w", err)
	}

	fieldsInfo, err := json.Marshal(request.FieldsInfo)
	if err != nil {
		return fmt.Errorf("error with fields info marshaling: %w", err)
	}

	qb = qb.Values(request.MethodName, request.ServiceName, request.RequestBody,
		string(headers), request.MethodType, request.IsApico, string(fieldsInfo), time.Now().Format(time.DateTime),
		request.Env, request.Url, response.JsonSchema, response.StatusCode, response.ResponseTime,
	)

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
