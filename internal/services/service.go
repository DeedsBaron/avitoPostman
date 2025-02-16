package services

import (
	"context"
	"net/http"

	_ "github.com/mattn/go-sqlite3"

	"cURLito/internal/models"
	"cURLito/internal/models/dto"
)

type paasApiCli interface {
	ListServices(ctx context.Context, token string) ([]models.ServiceList, error)
	ListBriefMethodsByServiceName(ctx context.Context, token, serviceName string) (dto.Docs, error)
}

type apiSchemaStorageCli interface {
	GetApicoFileMappingByServiceName(ctx context.Context, serviceName string) (map[string]models.ApicoSchema, error)
}

type repo interface {
	InitMigrations(ctx context.Context) error
	GetFavouriteServicesGroupedByServiceName(ctx context.Context) (map[string]struct{}, error)
	CreateFavouriteServiceBatch(ctx context.Context, fs []models.FavouriteService) error
	GetFavouriteServices(ctx context.Context) ([]models.Service, error)
	DeleteServiceFromFavourites(ctx context.Context, serviceName string) error
	DeleteMethodFromFavourites(ctx context.Context, methodName string) error
	UpdateFavouriteService(ctx context.Context, serviceName, methodName string, update dto.UpdateRepository) error
	CreateHistory(ctx context.Context, r models.HttpRequest, response models.HttpResponse) error
	GetHistory(ctx context.Context) ([]models.History, error)
}

type httpClientExecutor interface {
	Do(req *http.Request) (*http.Response, error)
}

// App struct
type App struct {
	ctx                 context.Context
	repo                repo
	paasApiClient       paasApiCli
	apiSchemaStorageCli apiSchemaStorageCli
	httpExecutor        httpClientExecutor

	user *models.User

	servicesNameToIsFavourite map[string]bool
}

// NewApp creates a new App application struct
func NewApp(repo repo) *App {
	return &App{
		repo: repo,
	}
}
