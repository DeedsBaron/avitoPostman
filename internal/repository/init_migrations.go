package repository

import (
	"context"
	"fmt"
	"log"
)

type Migration struct {
	ID  int
	SQL string
}

const historyLimit = 1000

func (r Repo) InitMigrations(ctx context.Context) error {
	const createMigrationsTableSQL = `
	CREATE TABLE IF NOT EXISTS migrations (
        id INTEGER PRIMARY KEY
    );`
	_, err := r.GetDb(ctx).Exec(createMigrationsTableSQL)
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	migrations := []Migration{
		{
			ID: 1,
			SQL: `
				CREATE TABLE IF NOT EXISTS favourite (
                    id INTEGER PRIMARY KEY,
                    method_name TEXT,
                    service_name TEXT,
                    json_schema TEXT,
                    headers JSON,
                    url JSON,
                    method_type TEXT,
                    is_apico BOOLEAN DEFAULT FALSE,
                    CONSTRAINT unique_service_method UNIQUE (service_name, method_name)
                );`,
		},
		{
			ID:  2,
			SQL: `ALTER TABLE favourite ADD COLUMN fields_info TEXT;`,
		},
		{
			ID:  3,
			SQL: `ALTER TABLE favourite ADD COLUMN env TEXT;`,
		},
		{
			ID: 4,
			SQL: `CREATE TABLE IF NOT EXISTS history (
                    id INTEGER PRIMARY KEY,
                    method_name TEXT NOT NULL,
                    service_name TEXT not null,
                    json_schema TEXT not null,
                    headers JSON not null,
                    url TEXT not null,
                    method_type TEXT not null,
                    is_apico BOOLEAN DEFAULT FALSE,
                    fields_info TEXT,
                    env TEXT not null,
                    created_at TEXT not null,
                    response_json_schema TEXT not null, 
                    response_status_code integer not null,
                    response_time integer not null
                );`,
		},
		{
			ID: 5,
			SQL: fmt.Sprintf(`CREATE TRIGGER maintain_history_limit
				AFTER INSERT ON history
				WHEN (SELECT COUNT(*) FROM history) > %d
				BEGIN
					DELETE FROM history
					WHERE id = (SELECT id FROM history ORDER BY id ASC LIMIT 1);
				END;`, historyLimit),
		},
		{
			ID: 6,
			SQL: `CREATE TABLE IF NOT EXISTS favourite_bus (
                    id INTEGER PRIMARY KEY,
                    bus_type TEXT NOT NULL,
                    topic_name TEXT NOT NULL,
                    description TEXT,
                    json_schema TEXT NOT NULL,
					owner TEXT,
					producers TEXT[] NOT NULL,
					consumers TEXT[] NOT NULL,
					is_consuming BOOLEAN DEFAULT FALSE,
                    CONSTRAINT unique_topic_name UNIQUE (topic_name)
                );`,
		},
	}

	for _, migration := range migrations {
		// Check if the migration has already been applied
		var exists bool
		err := r.GetDb(ctx).QueryRow("SELECT EXISTS (SELECT 1 FROM migrations WHERE id = ?)", migration.ID).Scan(&exists)
		if err != nil {
			return fmt.Errorf("failed to check migration %d: %w", migration.ID, err)
		}

		if !exists {
			// Apply the migration
			_, err := r.GetDb(ctx).Exec(migration.SQL)
			if err != nil {
				return fmt.Errorf("failed to apply migration %d: %w", migration.ID, err)
			}

			// Mark the migration as applied
			_, err = r.GetDb(ctx).Exec("INSERT INTO migrations (id) VALUES (?)", migration.ID)
			if err != nil {
				return fmt.Errorf("failed to record migration %d: %w", migration.ID, err)
			}

			log.Printf("applied migration %d", migration.ID)
		} else {
			log.Printf("migration %d already applied", migration.ID)
		}
	}

	log.Printf("all migrations applied successfully")
	return nil
}
