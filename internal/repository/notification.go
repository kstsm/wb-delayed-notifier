package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/kstsm/wb-delayed-notifier/internal/apperrors"
	"github.com/kstsm/wb-delayed-notifier/internal/models"
)

func (r *Repository) CreateNotification(ctx context.Context, n *models.Notification) error {
	_, err := r.conn.Exec(ctx, CreateNotification,
		n.ID,
		n.TelegramID,
		n.ChannelType,
		n.Payload,
		n.SendAt,
		n.Status,
		n.Attempts,
		n.CreatedAt,
		n.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create notifications: %w", err)
	}

	return nil
}

func (r *Repository) GetNotificationStatus(ctx context.Context, id string) (string, error) {
	var status string

	err := r.conn.QueryRow(ctx, GetNotificationStatus, id).Scan(&status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", apperrors.ErrNotificationNotFound
		}
		return "", err
	}

	return status, nil
}

func (r *Repository) CancelNotification(ctx context.Context, id string) (bool, error) {
	var currentStatus string
	err := r.conn.QueryRow(ctx, GetNotificationStatus, id).Scan(&currentStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	if currentStatus == "cancelled" {
		return false, apperrors.ErrNotificationAlreadyCancelled
	}

	var returnedID string
	err = r.conn.QueryRow(ctx, UpdateNotificationStatus, id, "cancelled").Scan(&returnedID)
	if err != nil {
		return false, err
	}

	return true, nil
}

func (r *Repository) GetAllNotifications(ctx context.Context) ([]*models.Notification, error) {
	rows, err := r.conn.Query(ctx, GetAllNotifications)
	if err != nil {
		return nil, fmt.Errorf("failed to query all notifications: %w", err)
	}
	defer rows.Close()

	var notifications []*models.Notification
	for rows.Next() {
		var notification models.Notification
		err := rows.Scan(
			&notification.ID,
			&notification.TelegramID,
			&notification.ChannelType,
			&notification.Payload,
			&notification.SendAt,
			&notification.Status,
			&notification.Attempts,
			&notification.CreatedAt,
			&notification.UpdatedAt,
			&notification.LastError,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan notification: %w", err)
		}
		notifications = append(notifications, &notification)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating notifications: %w", err)
	}

	if notifications == nil {
		notifications = []*models.Notification{}
	}

	return notifications, nil
}

func (r *Repository) UpdateNotificationStatus(ctx context.Context, id, status string) error {
	_, err := r.conn.Exec(ctx, UpdateNotificationStatus, id, status)
	if err != nil {
		return fmt.Errorf("failed to update notification status: %w", err)
	}
	return nil
}

func (r *Repository) UpdateNotificationAttempts(ctx context.Context, id string, attempts int, lastError *string) error {
	_, err := r.conn.Exec(ctx, UpdateNotificationAttempts, id, attempts, lastError)
	if err != nil {
		return fmt.Errorf("failed to update notification attempts: %w", err)
	}
	return nil
}
