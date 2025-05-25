package bus_manager

import (
	"cURLito/internal/models"
	"cURLito/internal/models/dto"
	"context"
)

type BusManager interface {
	SetClients(authProvider authProvider, client paasApiClient)
}

type paasApiClient interface {
	ListDatabusTopics(ctx context.Context, token string) ([]dto.DatabusTopicInfo, error)
	GetDatabusParticipantsInfo(ctx context.Context, token, topicName string) (dto.DatabusParticipantsInfo, error)
	ListBriefMethodsByServiceName(ctx context.Context, token, serviceName string) (dto.Docs, error)
}

type repo interface {
	GetFavouriteBus(ctx context.Context, filter models.FavouriteBusFilter) (map[string]*models.FavouriteBusInfo, error)
	CreateFavouriteBus(ctx context.Context, fs []models.FavouriteBusInfo) error
	UpdateFavouriteBus(ctx context.Context, topicName, busType string, update dto.UpdateBus) error
	DeleteBusFromFavourites(ctx context.Context, busType, topicName string) error
}

type authProvider interface {
	GetToken() (string, error)
	GetUser() models.User
}

type Producer struct {
}

type Service struct {
	ctx  context.Context
	repo repo

	paasApiClient paasApiClient
	authProvider  authProvider
}

func NewService(repo repo) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) SetContext(ctx context.Context) {
	s.ctx = ctx
}

func (s *Service) SetClients(authProvider authProvider, paasApiClient paasApiClient) {
	s.paasApiClient = paasApiClient
	s.authProvider = authProvider
}
