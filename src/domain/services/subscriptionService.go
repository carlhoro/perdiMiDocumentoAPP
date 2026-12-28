package services

import (
	"context"

	"perdimidocumento/src/domain/ports"
)

type SubscriptionService struct {
	Repository ports.ISubscriptionRepository
}

func (s SubscriptionService) Subscribe(ctx context.Context, userID int64, number string) error {
	return s.Repository.Subscribe(ctx, userID, number)
}
