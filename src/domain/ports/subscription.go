package ports

import "context"

type ISubscriptionRepository interface {
	// Subscribe enforces the per-user limit atomically; existing subscriptions remain valid.
	Subscribe(context.Context, int64, string, int) error
}

type ISubscriptionManager interface {
	Subscribe(context.Context, int64, string) error
}
