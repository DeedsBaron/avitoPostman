package app

import (
	"cURLito/internal/repository"
	"cURLito/internal/services/bus_manager"
	"cURLito/internal/services/http_manager"
	"context"
)

type App struct {
	ctx  context.Context
	repo repository.Repo

	httpManagerClientSetter http_manager.HttpManager
	busManagerClientSetter  bus_manager.BusManager
}

func NewApp(repo repository.Repo,
	httpManagerClientSetter http_manager.HttpManager,
	busManagerClientSetter bus_manager.BusManager) *App {
	return &App{
		repo:                    repo,
		httpManagerClientSetter: httpManagerClientSetter,
		busManagerClientSetter:  busManagerClientSetter,
	}
}
