package ports

import (
	"context"

	"perdimidocumento/src/domain/models"
)

type INotificationRepository interface {
	FindNotificationsByUser(context.Context, int64) ([]models.Notification, error)
}

type INotificationReader interface {
	ListNotifications(context.Context, int64) ([]models.Notification, error)
}
