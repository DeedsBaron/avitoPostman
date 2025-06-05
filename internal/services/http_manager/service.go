package http_manager

import (
	"context"
	"net/http"

	_ "github.com/mattn/go-sqlite3"

	"cURLito/internal/models"
	"cURLito/internal/models/dto"
)

type HttpManager interface {
	SetClients(authProvider authProvider,
		paasApiClient paasApiCli,
		apiSchemaStorageCli apiSchemaStorageCli,
		httpExecutor httpClientExecutor,
		serviceReleases serviceReleases,
	)
}

type paasApiCli interface {
	ListServices(ctx context.Context, token string) ([]models.ServiceList, error)
	ListBriefMethodsByServiceName(ctx context.Context, token, serviceName string) (dto.Docs, error)
}

type apiSchemaStorageCli interface {
	GetApicoFileMappingByServiceName(ctx context.Context, serviceName string) (map[string]models.ApicoSchema, error)
}

type serviceReleases interface {
	GetDeployedReleasesInfo(ctx context.Context, serviceName string, env string) ([]models.DeployedReleaseInfo, error)
}

type repo interface {
	GetFavouriteServicesGroupedByServiceName(ctx context.Context) (map[string]struct{}, error)
	CreateFavouriteServiceBatch(ctx context.Context, fs []models.FavouriteService) error
	GetFavouriteServices(ctx context.Context) ([]models.Service, error)
	DeleteServiceFromFavourites(ctx context.Context, serviceName string) error
	DeleteMethodFromFavourites(ctx context.Context, methodName string) error
	UpdateFavouriteService(ctx context.Context, serviceName, methodName string, update dto.UpdateRepository) error
	CreateHistory(ctx context.Context, r models.HttpRequest, response models.HttpResponse) error
	GetHistory(ctx context.Context) ([]models.History, error)
}

type authProvider interface {
	GetToken() (string, error)
	GetUser() models.User
}

type httpClientExecutor interface {
	Do(req *http.Request) (*http.Response, error)
}
type Service struct {
	repo repo

	ctx                 context.Context
	paasApiClient       paasApiCli
	apiSchemaStorageCli apiSchemaStorageCli
	httpExecutor        httpClientExecutor
	authProvider        authProvider
	serviceReleases     serviceReleases
}

func NewService(repo repo) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) SetClients(authProvider authProvider,
	paasApiClient paasApiCli,
	apiSchemaStorageCli apiSchemaStorageCli,
	httpExecutor httpClientExecutor,
	serviceReleases serviceReleases) {

	s.paasApiClient = paasApiClient
	s.apiSchemaStorageCli = apiSchemaStorageCli
	s.httpExecutor = httpExecutor
	s.authProvider = authProvider
	s.serviceReleases = serviceReleases
}

func (s *Service) SetContext(ctx context.Context) {
	s.ctx = ctx
}
