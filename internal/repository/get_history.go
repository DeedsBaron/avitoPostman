package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"cURLito/internal/models"
	"cURLito/internal/utils"
)

const (
	formatLayout = "2006-01-02 15:04:05"
)

func (r Repo) GetHistory(ctx context.Context) ([]models.History, error) {
	qb := utils.PgQb().
		Select("id",
			"method_name",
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
			"response_time").
		From(historyTable).
		OrderBy("created_at desc")

	query, args, err := qb.ToSql()
	if err != nil {
		return nil, fmt.Errorf("pgQb.ToSql: %w", err)
	}

	rows, err := r.GetDb(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("db.QueryContext: %w", err)
	}
	defer rows.Close()

	history := make([]models.History, 0)

	for rows.Next() {
		var methodName, serviceName, jsonSchema, rawHeaders, methodType, url, responseJsonSchema, env, createdAtStr string
		var statusCode, responseTime, id int64
		var isApico bool
		var rawFieldsInfo sql.NullString

		err := rows.Scan(&id,
			&methodName,
			&serviceName,
			&jsonSchema,
			&rawHeaders,
			&methodType,
			&isApico,
			&rawFieldsInfo,
			&createdAtStr,
			&env,
			&url,
			&responseJsonSchema,
			&statusCode,
			&responseTime)
		if err != nil {
			return nil, fmt.Errorf("rows.Scan: %w", err)
		}

		var headers []models.Header
		err = json.Unmarshal([]byte(rawHeaders), &headers)
		if err != nil {
			return nil, fmt.Errorf("json.Unmarshal: %w", err)
		}

		var fieldsInfo map[string]models.FieldInfo
		if rawFieldsInfo.Valid {
			err = json.Unmarshal([]byte(rawFieldsInfo.String), &fieldsInfo)
			if err != nil {
				return nil, fmt.Errorf("json.Unmarshal: %w", err)
			}
		}

		createdAt, err := time.Parse(time.DateTime, createdAtStr)
		if err != nil {
			return nil, fmt.Errorf("time.Parse: %w", err)
		}

		history = append(history, models.History{
			ID:                id,
			ServiceName:       serviceName,
			MethodName:        methodName,
			JsonSchema:        jsonSchema,
			FieldsInfo:        fieldsInfo,
			Headers:           headers,
			MethodType:        methodType,
			IsApico:           isApico,
			Url:               url,
			Env:               env,
			StatusCode:        int(statusCode),
			ResponseTime:      responseTime,
			ResponseJsonShema: responseJsonSchema,
			CreatedAt:         createdAt.Format(formatLayout),
		})
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows.Err: %w", err)
	}

	return history, nil
}
