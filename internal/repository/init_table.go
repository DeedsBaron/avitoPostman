package repository

import (
	"context"
	"fmt"
	"log"
)

func (r Repo) InitTable(ctx context.Context) error {
	createBriefMethodsTableSQL := `
		create table if not exists favourite (
		id integer primary key,
		brief_method_name text,
		service_name text,
		json_schema text,
		headers jsonb,
		url jsonb,
		method_type text,
		is_apico boolean default false,
		constraint unique_service_method unique (service_name, brief_method_name)
	);`

	_, err := r.GetDb(ctx).Exec(createBriefMethodsTableSQL)
	if err != nil {
		return fmt.Errorf("db.Exec: %w", err)
	}

	log.Printf("db table inited")

	return nil
}
