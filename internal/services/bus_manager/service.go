package bus_manager

import (
	"cURLito/internal/models"
	"cURLito/internal/models/dto"
	"context"
	"sync"

	"github.com/AlekSi/pointer"
	"github.com/labstack/gommon/log"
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
	UpdateFavouriteBus(ctx context.Context, busType, topicName string, update dto.UpdateBus) error
	DeleteBusFromFavourites(ctx context.Context, busType, topicName string) error
}

type authProvider interface {
	GetToken() (string, error)
	GetUser() models.User
}

type ConsumerWG struct {
	wg        *sync.WaitGroup
	isRunning bool
	cancel    context.CancelFunc
}

type Service struct {
	ctx  context.Context
	repo repo

	paasApiClient paasApiClient
	authProvider  authProvider

	consumersWg map[string]*ConsumerWG
}

func NewService(repo repo) *Service {
	return &Service{
		consumersWg: make(map[string]*ConsumerWG),
		repo:        repo,
	}
}

func (s *Service) SetContext(ctx context.Context) {
	s.ctx = ctx

	// если аварийно завершили процесс на всякий случай проставим для консистентности стейт консьюмеров
	favBus, err := s.repo.GetFavouriteBus(ctx, models.FavouriteBusFilter{
		IsConsuming: pointer.To(true),
	})
	if err != nil {
		log.Errorf("busManager: SetContext: repo.GetFavouriteBus: %v", err)
		return
	}
	for _, v := range favBus {
		err = s.repo.UpdateFavouriteBus(ctx, v.BusType, v.TopicName, dto.UpdateBus{
			IsConsuming: pointer.To(false),
		})
		if err != nil {
			log.Errorf("busManager: SetContext: repo.UpdateFavouriteBus: %v", err)
		}
	}
}

func (s *Service) SetClients(authProvider authProvider, paasApiClient paasApiClient) {
	s.paasApiClient = paasApiClient
	s.authProvider = authProvider
}
