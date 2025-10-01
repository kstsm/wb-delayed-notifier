package repository

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kstsm/wb-delayed-notifier/internal/models"
)

type RepositoryI interface {
	CreateNotification(ctx context.Context, n *models.Notification) error
	GetNotificationStatus(ctx context.Context, id string) (string, error)
	CancelNotification(ctx context.Context, id string) (bool, error)
	GetAllNotifications(ctx context.Context) ([]*models.Notification, error)
	UpdateNotificationStatus(ctx context.Context, id, status string) error
	UpdateNotificationAttempts(ctx context.Context, id string, attempts int, lastError *string) error
}

type Repository struct {
	conn *pgxpool.Pool
}

func NewRepository(conn *pgxpool.Pool) RepositoryI {
	return &Repository{
		conn: conn,
	}
}
