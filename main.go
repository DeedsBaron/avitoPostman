package main

import (
	"embed"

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
	database := db.NewDatabase()
	repo := repository.NewRepo(database)

	// Create an instance of the app structure
	app := services.NewApp(repo)

	// Create application with options
	err := wails.Run(&options.App{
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
