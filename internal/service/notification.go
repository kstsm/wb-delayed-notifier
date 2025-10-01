package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/gookit/slog"
	"github.com/kstsm/wb-delayed-notifier/internal/apperrors"
	"github.com/kstsm/wb-delayed-notifier/internal/dto"
	"github.com/kstsm/wb-delayed-notifier/internal/models"
	"time"
)

func (s *Service) CreateNotification(ctx context.Context, req dto.CreateNotifyRequest) (*dto.CreateNotifyResponse, error) {
	id := uuid.New()
	now := time.Now()
	notification := &models.Notification{
		ID:          id,
		TelegramID:  req.TelegramID,
		ChannelType: "telegram",
		Payload:     req.Payload,
		SendAt:      req.SendAt,
		Status:      "scheduled",
		Attempts:    0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateNotification(ctx, notification); err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	if err := s.queue.PublishNotification(ctx, notification); err != nil {
		slog.Warn("Failed to publish notification to queue", "id", id, "error", err)
	}

	fields := map[string]interface{}{
		"status":  notification.Status,
		"channel": notification.ChannelType,
		"send_at": notification.SendAt.Format(time.RFC3339),
	}
	if err := s.cache.SetHash(ctx, "notify:"+id.String(), fields, 0); err != nil {
		slog.Warn("Failed to update cache", "id", id, "error", err)
	}

	return &dto.CreateNotifyResponse{
		ID:     id.String(),
		Status: notification.Status,
	}, nil
}

func (s *Service) GetNotificationStatus(ctx context.Context, id string) (string, error) {
	status, err := s.cache.GetHashField(ctx, "notify:"+id, "status")
	if err != nil {
		status, err = s.repo.GetNotificationStatus(ctx, id)
		if err != nil {
			return "", apperrors.ErrNotificationNotFound
		}

		fields := map[string]interface{}{"status": status}
		if cacheErr := s.cache.SetHash(ctx, "notify:"+id, fields, 0); cacheErr != nil {
			slog.Warn("Failed to update cache", "id", id, "error", cacheErr)
		}
	}

	return status, nil
}

func (s *Service) CancelNotification(ctx context.Context, id string) error {
	found, err := s.repo.CancelNotification(ctx, id)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotificationAlreadyCancelled) {
			return apperrors.ErrNotificationAlreadyCancelled
		}
		return fmt.Errorf("failed to cancel notification in DB: %w", err)
	}
	if !found {
		return apperrors.ErrNotificationNotFound
	}

	fields := map[string]interface{}{"status": "cancelled"}
	if err := s.cache.SetHash(ctx, "notify:"+id, fields, 24*time.Hour); err != nil {
		slog.Warn("Failed to update cache for cancelled notification", "id", id, "error", err)
	}

	return nil
}

func (s *Service) GetAllNotifications(ctx context.Context) ([]*models.Notification, error) {
	return s.repo.GetAllNotifications(ctx)
}
