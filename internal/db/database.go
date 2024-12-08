package db

import (
	"context"
	"database/sql"
	"log"
	"os"
	"path/filepath"
)

const (
	storeDir = "AvitoPostman"
	dbName   = "avito-postman.db"
)

type Database struct {
	db *sql.DB
}

func NewDatabase() Database {
	// Get the user's application support directory
	appSupportDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("Failed to get user config directory: %v", err)
	}

	// Construct the full path for the directory and database file
	dirPath := filepath.Join(appSupportDir, storeDir)
	dbFile := filepath.Join(dirPath, dbName)

	// Ensure the directory exists
	err = os.MkdirAll(dirPath, os.ModePerm)
	if err != nil {
		log.Fatalf("Failed to create directory %s: %v", dirPath, err)
	}

	log.Printf("Created directory %s", dirPath)

	// Open the SQLite database
	db, err := sql.Open("sqlite3", dbFile)
	if err != nil {
		log.Fatalf("Failed to open SQLite database %s: %v", dbFile, err)
	}

	log.Printf("SQLite database opened %s", dbFile)

	return Database{db: db}
}

func (d Database) GetDb(ctx context.Context) *sql.DB {
	return d.db
}
