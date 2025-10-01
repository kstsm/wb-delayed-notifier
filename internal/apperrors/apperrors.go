package apperrors

import "errors"

var (
	ErrNotificationNotFound         = errors.New("notification not found")
	ErrNotificationAlreadyCancelled = errors.New("notification already cancelled")
)
