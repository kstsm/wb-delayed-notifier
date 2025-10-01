package notifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/gookit/slog"
	"github.com/kstsm/wb-delayed-notifier/internal/config"
	"github.com/kstsm/wb-delayed-notifier/internal/models"
	"net/http"
	"time"
)

type NotifierI interface {
	SendNotification(ctx context.Context, notification *models.Notification) error
}

type TelegramNotifier struct {
	cfg    config.TelegramConfig
	client *http.Client
}

func NewTelegramNotifier(cfg config.TelegramConfig) *TelegramNotifier {
	return &TelegramNotifier{
		cfg: cfg,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type TelegramMessage struct {
	ChatID int    `json:"chat_id"`
	Text   string `json:"text"`
}

type TelegramResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description,omitempty"`
}

func (t *TelegramNotifier) SendNotification(ctx context.Context, notification *models.Notification) error {
	if t.cfg.BotToken == "" {
		return fmt.Errorf("telegram bot token is not configured")
	}

	var payload struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(notification.Payload), &payload); err != nil {
		return fmt.Errorf("failed to parse payload: %w", err)
	}

	if payload.Text == "" {
		return fmt.Errorf("text is empty in payload")
	}

	message := TelegramMessage{
		ChatID: notification.TelegramID,
		Text:   payload.Text,
	}

	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.cfg.BotToken)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	slog.Infof("Sending Telegram notification: %s", notification.ID)
	resp, err := t.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var telegramResp TelegramResponse
		if err := json.NewDecoder(resp.Body).Decode(&telegramResp); err != nil {
			return fmt.Errorf("telegram API error: status %d", resp.StatusCode)
		}
		return fmt.Errorf("telegram API error: %s", telegramResp.Description)
	}

	var telegramResp TelegramResponse
	if err := json.NewDecoder(resp.Body).Decode(&telegramResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	if !telegramResp.OK {
		return fmt.Errorf("telegram API error: %s", telegramResp.Description)
	}

	slog.Infof("Successfully sent Telegram notification: %s", notification.ID)
	return nil
}
