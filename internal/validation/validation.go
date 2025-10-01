package validation

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidUserID  = errors.New("user_id должен быть числом от 7 до 15 цифр")
	ErrInvalidChannel = errors.New("channel должен быть 'telegram'")
	ErrInvalidPayload = errors.New("payload должен содержать валидный JSON с полем 'text'")
	ErrInvalidSendAt  = errors.New("send_at должно быть в будущем")
	ErrInvalidText    = errors.New("text не может быть пустым")
)

func ValidateCreateNotificationRequest(telegramID int, channel, payload string, sendAt time.Time) error {
	if err := ValidateUserID(telegramID); err != nil {
		return err
	}

	if err := ValidateChannel(channel); err != nil {
		return err
	}

	if err := ValidatePayload(payload); err != nil {
		return err
	}

	if err := ValidateSendAt(sendAt); err != nil {
		return err
	}

	return nil
}

func ValidateUserID(telegramID int) error {
	if telegramID <= 0 {
		return ErrInvalidUserID
	}

	length := len(fmt.Sprintf("%d", telegramID))
	if length < 7 || length > 15 {
		return ErrInvalidUserID
	}

	return nil
}

func ValidateChannel(channel string) error {
	if channel != "telegram" {
		return ErrInvalidChannel
	}
	return nil
}

func ValidatePayload(payload string) error {
	payload = strings.TrimSpace(payload)
	if payload == "" {
		return ErrInvalidPayload
	}

	var data struct {
		Text string `json:"text"`
	}

	if err := json.Unmarshal([]byte(payload), &data); err != nil {
		return ErrInvalidPayload
	}

	if strings.TrimSpace(data.Text) == "" {
		return ErrInvalidText
	}

	return nil
}

func ValidateSendAt(sendAt time.Time) error {
	now := time.Now()
	if sendAt.Before(now) {
		return ErrInvalidSendAt
	}
	return nil
}
