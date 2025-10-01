package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gookit/slog"
	"github.com/kstsm/wb-delayed-notifier/internal/config"
	"github.com/kstsm/wb-delayed-notifier/internal/models"
	"github.com/rabbitmq/amqp091-go"
	"math"
	"strings"
	"time"
)

type QueueI interface {
	PublishNotification(ctx context.Context, notification *models.Notification) error
	ConsumeNotifications(ctx context.Context, handler func(*models.Notification) error) error
	Close() error
}

type RabbitMQ struct {
	conn    *amqp091.Connection
	channel *amqp091.Channel
	queue   amqp091.Queue
	cfg     config.Config
}

func NewRabbitMQ(cfg config.Config) (*RabbitMQ, error) {
	conn, err := amqp091.Dial(cfg.RabbitMQ.DSN)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	queue, err := ch.QueueDeclare(
		cfg.RabbitMQ.QueueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare queue: %w", err)
	}

	return &RabbitMQ{
		conn:    conn,
		channel: ch,
		queue:   queue,
		cfg:     cfg,
	}, nil
}

func (r *RabbitMQ) PublishNotification(ctx context.Context, notification *models.Notification) error {
	body, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("failed to marshal notification: %w", err)
	}

	delay := time.Until(notification.SendAt)
	if delay < 0 {
		delay = 0
	}

	if delay > 24*time.Hour {
		return fmt.Errorf("delay too long: %v", delay)
	}

	err = r.channel.PublishWithContext(
		ctx,
		"",
		r.queue.Name,
		false,
		false,
		amqp091.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp091.Persistent,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	slog.Infof("Published notification to queue: %s, delay: %v", notification.ID, delay)
	return nil
}

func (r *RabbitMQ) ConsumeNotifications(ctx context.Context, handler func(*models.Notification) error) error {
	msgs, err := r.channel.Consume(
		r.queue.Name,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	slog.Info("Started consuming notifications from queue")

	for {
		select {
		case <-ctx.Done():
			slog.Info("Stopping notification consumer")
			return ctx.Err()
		case msg, ok := <-msgs:
			if !ok {
				slog.Info("Message channel closed")
				return nil
			}

			var notification models.Notification
			if err := json.Unmarshal(msg.Body, &notification); err != nil {
				slog.Error("Failed to unmarshal notification", "error", err)
				msg.Nack(false, false)
				continue
			}

			slog.Infof("Processing notification: %s", notification.ID)

			if notification.Status != "scheduled" {
				msg.Ack(false)
				continue
			}

			if err := handler(&notification); err != nil {
				slog.Error("Failed to process notification", "id", notification.ID, "error", err)

				if strings.Contains(err.Error(), "failed after") {
					slog.Infof("Notification %s marked as failed, not retrying", notification.ID)
					msg.Ack(false)
					continue
				}

				notification.Attempts++

				delay := r.calculateRetryDelay(notification.Attempts)

				slog.Infof("Retrying notification %s in %v (attempt %d)", notification.ID, delay, notification.Attempts)

				go func() {
					time.Sleep(delay)
					if err := r.PublishNotification(ctx, &notification); err != nil {
						slog.Error("Failed to republish notification", "id", notification.ID, "error", err)
					}
				}()

				msg.Ack(false)
				continue
			}

			msg.Ack(false)
			slog.Infof("Successfully processed notification: %s", notification.ID)
		}
	}
}

func (r *RabbitMQ) Close() error {
	if r.channel != nil {
		if err := r.channel.Close(); err != nil {
			slog.Error("Failed to close channel", "error", err)
		}
	}
	if r.conn != nil {
		if err := r.conn.Close(); err != nil {
			slog.Error("Failed to close connection", "error", err)
		}
	}
	return nil
}

func (r *RabbitMQ) calculateRetryDelay(attempts int) time.Duration {
	delaySeconds := math.Pow(2, float64(attempts))
	delay := time.Duration(delaySeconds) * time.Second

	maxDelay := 5 * time.Minute
	if delay > maxDelay {
		delay = maxDelay
	}

	return delay
}
