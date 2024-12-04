package repository

import (
	"context"
	"fmt"
)

func (r Repo) Init(ctx context.Context) error {
	createBriefMethodsTableSQL := `
		create table if not exists favourite (
		id integer primary key,
		brief_method_name text,
		service_name text,
		json_schema text
	);`

	_, err := r.GetDb(ctx).Exec(createBriefMethodsTableSQL)
	if err != nil {
		return fmt.Errorf("db.Exec: %w", err)
	}

	return nil
}
