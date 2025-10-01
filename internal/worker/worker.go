package worker

import (
	"context"
	"fmt"
	"github.com/gookit/slog"
	"github.com/kstsm/wb-delayed-notifier/internal/cache"
	"github.com/kstsm/wb-delayed-notifier/internal/models"
	"github.com/kstsm/wb-delayed-notifier/internal/notifier"
	"github.com/kstsm/wb-delayed-notifier/internal/queue"
	"github.com/kstsm/wb-delayed-notifier/internal/repository"
	"time"
)

const maxAttempts = 5

type Worker struct {
	queue    queue.QueueI
	notifier notifier.NotifierI
	repo     repository.RepositoryI
	cache    cache.CacheI
}

func NewWorker(queue queue.QueueI, notifier notifier.NotifierI, repo repository.RepositoryI, cache cache.CacheI) *Worker {
	return &Worker{
		queue:    queue,
		notifier: notifier,
		repo:     repo,
		cache:    cache,
	}
}

func (w *Worker) Start(ctx context.Context) error {
	slog.Info("Starting notification worker")

	return w.queue.ConsumeNotifications(ctx, w.processNotification)
}

func (w *Worker) processNotification(notification *models.Notification) error {
	ctx := context.Background()

	slog.Infof("Processing notification: %s, attempts: %d", notification.ID, notification.Attempts)

	status, err := w.repo.GetNotificationStatus(ctx, notification.ID.String())
	if err != nil {
		slog.Error("Failed to get notification status", "id", notification.ID, "error", err)
		return err
	}

	if status == "cancelled" {
		slog.Infof("Notification %s is cancelled, skipping", notification.ID)
		return nil
	}

	if time.Now().Before(notification.SendAt) {
		slog.Infof("Notification %s is not ready yet, will retry later", notification.ID)
		return fmt.Errorf("notification not ready yet")
	}

	err = w.notifier.SendNotification(ctx, notification)
	if err != nil {
		slog.Error("Failed to send notification", "id", notification.ID, "error", err)

		attempts := notification.Attempts + 1
		errorMsg := err.Error()

		if err := w.repo.UpdateNotificationAttempts(ctx, notification.ID.String(), attempts, &errorMsg); err != nil {
			slog.Error("Failed to update notification attempts", "id", notification.ID, "error", err)
		}

		if attempts >= maxAttempts {
			if err := w.repo.UpdateNotificationStatus(ctx, notification.ID.String(), "failed"); err != nil {
				slog.Error("Failed to update notification status to failed", "id", notification.ID, "error", err)
			}

			if cacheErr := w.updateCacheStatus(ctx, notification.ID.String(), "failed"); cacheErr != nil {
				slog.Warn("Failed to update cache for failed notification", "id", notification.ID, "error", cacheErr)
			}

			slog.Warnf("Notification %s failed after %d attempts (max: %d)", notification.ID, attempts, maxAttempts)
			return fmt.Errorf("notification failed after %d attempts (max: %d): %w", attempts, maxAttempts, err)
		}

		return fmt.Errorf("notification send failed (attempt %d/%d): %w", attempts, maxAttempts, err)
	}

	if err := w.repo.UpdateNotificationStatus(ctx, notification.ID.String(), "sent"); err != nil {
		slog.Error("Failed to update notification status to sent", "id", notification.ID, "error", err)
		return err
	}

	if cacheErr := w.updateCacheStatus(ctx, notification.ID.String(), "sent"); cacheErr != nil {
		slog.Warn("Failed to update cache for sent notification", "id", notification.ID, "error", cacheErr)
	}

	slog.Infof("Successfully processed notification: %s", notification.ID)
	return nil
}

func (w *Worker) updateCacheStatus(ctx context.Context, id, status string) error {
	fields := map[string]interface{}{
		"status": status,
	}
	return w.cache.SetHash(ctx, "notify:"+id, fields, 0)
}
