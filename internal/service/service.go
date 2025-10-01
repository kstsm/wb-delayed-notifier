package service

import (
	"context"
	"github.com/kstsm/wb-delayed-notifier/internal/cache"
	"github.com/kstsm/wb-delayed-notifier/internal/dto"
	"github.com/kstsm/wb-delayed-notifier/internal/models"
	"github.com/kstsm/wb-delayed-notifier/internal/queue"
	"github.com/kstsm/wb-delayed-notifier/internal/repository"
)

type ServiceI interface {
	CreateNotification(ctx context.Context, req dto.CreateNotifyRequest) (*dto.CreateNotifyResponse, error)
	GetNotificationStatus(ctx context.Context, id string) (string, error)
	CancelNotification(ctx context.Context, id string) error
	GetAllNotifications(ctx context.Context) ([]*models.Notification, error)
}

type Service struct {
	repo  repository.RepositoryI
	cache cache.CacheI
	queue queue.QueueI
}

func NewService(repo repository.RepositoryI, cache cache.CacheI, queue queue.QueueI) *Service {
	return &Service{
		repo:  repo,
		cache: cache,
		queue: queue,
	}
}
