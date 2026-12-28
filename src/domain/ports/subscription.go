package ports

import "context"

type SubscriptionRepository interface {
	Subscribe(context.Context, int64, string) error
}

type SubscriptionManager interface {
	Subscribe(context.Context, int64, string) error
}
