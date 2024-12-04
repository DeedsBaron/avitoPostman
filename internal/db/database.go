package db

import (
	"context"
	"database/sql"
	"log"
	"os"
	"path/filepath"
)

const (
	storeDir = ".store"
	dbName   = "avito-postman.db"
)

type Database struct {
	db *sql.DB
}

func NewDatabase() Database {
	dbFile := filepath.Join(storeDir, dbName)

	// Существует ли дира, если нет создаем
	err := os.MkdirAll(storeDir, os.ModePerm)
	if err != nil {
		log.Fatalf("failed to create .store directory: %v", err)
	}

	db, err := sql.Open("sqlite3", dbFile)
	if err != nil {
		log.Fatal(err)
	}

	return Database{db: db}
}

func (d Database) GetDb(ctx context.Context) *sql.DB {
	return d.db
}
