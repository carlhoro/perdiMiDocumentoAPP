package services

import (
	"context"

	"perdimidocumento/src/domain/models"
	"perdimidocumento/src/domain/ports"
)

type NotificationService struct {
	Repository ports.INotificationRepository
}

func (s NotificationService) ListNotifications(ctx context.Context, userID int64) ([]models.Notification, error) {
	return s.Repository.FindNotificationsByUser(ctx, userID)
}
