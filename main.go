package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"AvitoPostman/internal/db"
	"AvitoPostman/internal/repository"
	"AvitoPostman/internal/services"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	file, err := initLog()
	if err != nil {
		log.Fatalf("initLog: %v", err)
	}

	defer file.Close()
	log.SetOutput(file)

	err = setEnvs()
	if err != nil {
		log.Fatalf("setEnvs: %v", err)
	}

	database := db.NewDatabase()
	repo := repository.NewRepo(database)

	// Create an instance of the app structure
	app := services.NewApp(repo)

	// Create application with options
	err = wails.Run(&options.App{
		Title:  "AvitoPostman",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		MinWidth:         640,
		MinHeight:        640,
		BackgroundColour: &options.RGBA{R: 28, G: 24, B: 24, A: 1},
		OnStartup:        app.Startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}

func setEnvs() error {
	err := os.Setenv("SERVICE_ATLAS_URL", "https://prod.k.avito.ru/service-atlas")
	if err != nil {
		return err
	}
	err = os.Setenv("SERVICE_SERVICE_SCHEMA_URL", "https://prod.k.avito.ru/service-service-schema")
	if err != nil {
		return err
	}

	err = os.Setenv("SERVICE_ATLAS_TIMEOUT", "30s")
	if err != nil {
		return err
	}

	err = os.Setenv("SERVICE_API_COMPOSITION_STORAGE_URL", "https://prod.k.avito.ru/service-api-composition-storage")
	if err != nil {
		return err
	}

	return nil
}

func initLog() (*os.File, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("error getting home directory: %w", err)
	}

	// Define the log directory and file
	logDir := filepath.Join(homeDir, "Library", "Logs", "AvitoPostman")
	logFile := filepath.Join(logDir, "app.log")

	// Create the log directory if it doesn't exist
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("error creating log directory: %w", err)
	}

	// Open the log file (create it if it doesn't exist, append if it does)
	file, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("error opening log file: %w", err)
	}

	return file, nil
}
