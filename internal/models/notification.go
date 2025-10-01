package models

import (
	"github.com/google/uuid"
	"time"
)

type Notification struct {
	ID          uuid.UUID
	TelegramID  int
	ChannelType string
	Payload     string
	SendAt      time.Time
	Status      string
	Attempts    int
	CreatedAt   time.Time
	UpdatedAt   time.Time
	LastError   *string
}
