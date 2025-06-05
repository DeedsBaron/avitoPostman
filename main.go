package main

import (
	"cURLito/internal/app"
	"cURLito/internal/db"
	"cURLito/internal/repository"
	"cURLito/internal/services/bus_manager"
	"cURLito/internal/services/http_manager"
	"context"
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed frontend/src/assets/patch_notes.md
var versionMD string

const appName = "cURLito"

func main() {
	version, err := extractVersion(versionMD)
	if err != nil {
		log.Fatalf("can't extract version from md: %v", err)
	}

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

	// Services
	httpManager := http_manager.NewService(repo)
	busManager := bus_manager.NewService(repo)

	// Create an instance of the app structure
	application := app.NewApp(repo, httpManager, busManager)

	// Create application with options
	err = wails.Run(&options.App{
		Title:  fmt.Sprintf("%s %s", appName, version),
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		MinWidth:         640,
		MinHeight:        640,
		BackgroundColour: &options.RGBA{R: 28, G: 24, B: 24, A: 1},
		OnStartup: func(ctx context.Context) {
			application.Startup(ctx)

			// важно передавать контекст в каждый сервис при старте приложения, чтобы фреймворк работал корректно
			httpManager.SetContext(ctx)
			busManager.SetContext(ctx)
		},
		// бинд нужен для того, чтобы фреймворк сгенерил ручки для фронта
		Bind: []interface{}{
			application,
			httpManager,
			busManager,
		},
		Mac: &mac.Options{
			WebviewIsTransparent: true,
			TitleBar: &mac.TitleBar{
				HideToolbarSeparator: true,
			},
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}

func setEnvs() error {
	err := os.Setenv("SERVICE_PAAS_API_URL", "https://paas-api.k.avito.ru")
	if err != nil {
		return err
	}

	err = os.Setenv("SERVICE_API_COMPOSITION_STORAGE_URL", "https://prod.k.avito.ru/service-api-composition-storage")
	if err != nil {
		return err
	}

	err = os.Setenv("SERVICE_SERVICE_RELEASES_URL", "https://prod.k.avito.ru/service-service-releases")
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

func extractVersion(md string) (string, error) {
	lines := strings.Split(md, "\n")
	if len(lines) == 0 {
		return "", fmt.Errorf("empty markdown file")
	}
	firstLine := lines[0]

	// Regex explanation:
	// (\d+\.\d+\.\d+(?:\s+\w+)?)
	// - \d+\.\d+\.\d+ : matches version numbers like 1.0.3
	// - (?:\s+\w+)? : optionally matches a qualifier (like "beta")
	re := regexp.MustCompile(`(\d+\.\d+\.\d+(?:\s+\w+)?)`)
	matches := re.FindStringSubmatch(firstLine)
	if len(matches) < 2 {
		return "", fmt.Errorf("version not found in first line")
	}

	return matches[1], nil
}
