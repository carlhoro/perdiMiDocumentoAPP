package ports

import (
	"context"
	"time"

	"perdimidocumento/src/domain/models"
)

type ISessionRepository interface {
	CreateSession(context.Context, int64, string, time.Time) error
	UserBySession(context.Context, string) (models.User, error)
	DeleteSession(context.Context, string) error
}

type IAuthManager interface {
	Register(context.Context, string, string) error
	Login(context.Context, string, string) (models.Session, error)
	UserByToken(context.Context, string) (models.User, error)
	Logout(context.Context, string) error
}
