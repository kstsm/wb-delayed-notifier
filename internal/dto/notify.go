package dto

import (
	"time"
)

type CreateNotifyRequest struct {
	TelegramID int       `json:"user_id"`
	Payload    string    `json:"payload"`
	SendAt     time.Time `json:"send_at"`
	Channel    string    `json:"-"`
}

type CreateNotifyResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}
