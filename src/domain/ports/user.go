package ports

import (
	"context"

	"perdimidocumento/src/domain/models"
)

type UserRepository interface {
	CreateUser(context.Context, string, string) error
	UserByName(context.Context, string) (models.User, error)
}
