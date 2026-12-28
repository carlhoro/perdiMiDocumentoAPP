package ports

import "context"

type ISubscriptionRepository interface {
	Subscribe(context.Context, int64, string) error
}

type ISubscriptionManager interface {
	Subscribe(context.Context, int64, string) error
}
