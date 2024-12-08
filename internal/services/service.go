package services

import (
	"context"
	"net/http"

	_ "github.com/mattn/go-sqlite3"

	"AvitoPostman/internal/models"
)

type atlasCli interface {
	ListServices(ctx context.Context) ([]models.ServiceList, error)
}

type schemaCli interface {
	ListBriefMethodsByServiceName(ctx context.Context, serviceName string) (models.Docs, error)
}

type repo interface {
	Init(ctx context.Context) error
	GetFavouriteServicesGroupedByServiceName(ctx context.Context) (map[string]struct{}, error)
	CreateFavouriteServiceBatch(ctx context.Context, fs []models.FavouriteService) error
	GetFavouriteServices(ctx context.Context) ([]models.Service, error)
	DeleteServiceFromFavourites(ctx context.Context, serviceName string) error
}

type httpClientExecutor interface {
	Do(req *http.Request) (*http.Response, error)
}

// App struct
type App struct {
	ctx          context.Context
	repo         repo
	atlasClient  atlasCli
	schemaCli    schemaCli
	httpExecutor httpClientExecutor

	user *models.User

	servicesNameToIsFavourite map[string]bool
}

// NewApp creates a new App application struct
func NewApp(repo repo) *App {
	return &App{
		repo: repo,
	}
}
