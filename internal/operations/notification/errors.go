package notification

import "errors"

var (
	// ErrNotificationNotFound is returned when a notification is not found.
	ErrNotificationNotFound = errors.New("notification not found")

	// ErrTemplateNotFound is returned when a notification template is not found.
	ErrTemplateNotFound = errors.New("notification template not found")

	// ErrNotificationNotOwned is returned when a notification does not belong to the authenticated user.
	ErrNotificationNotOwned = errors.New("notification does not belong to user")

	// ErrPushTokenNotFound is returned when a push token is not found.
	ErrPushTokenNotFound = errors.New("push token not found")
)
