package repository

import (
	"context"
	"fmt"
	"log"
)

func (r Repo) Init(ctx context.Context) error {
	createBriefMethodsTableSQL := `
		create table if not exists favourite (
		id integer primary key,
		brief_method_name text,
		service_name text,
		json_schema text,
		headers jsonb
	);`

	_, err := r.GetDb(ctx).Exec(createBriefMethodsTableSQL)
	if err != nil {
		return fmt.Errorf("db.Exec: %w", err)
	}

	log.Printf("db table inited")

	return nil
}
