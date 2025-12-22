package repository

import (
	"boilerplate-go-architecture-hexagonal/internal/core/model"
	"context"
)

type UserRepository interface {
	Create(ctx context.Context, user model.User) error
}
