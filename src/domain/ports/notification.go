package ports

import (
	"context"

	"perdimidocumento/src/domain/models"
)

type NotificationRepository interface {
	FindNotificationsByUser(context.Context, int64) ([]models.Notification, error)
}

type NotificationReader interface {
	ListNotifications(context.Context, int64) ([]models.Notification, error)
}
