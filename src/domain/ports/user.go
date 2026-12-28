package ports

import (
	"context"

	"perdimidocumento/src/domain/models"
)

type IUserRepository interface {
	CreateUser(context.Context, string, string) error
	UserByName(context.Context, string) (models.User, error)
}
