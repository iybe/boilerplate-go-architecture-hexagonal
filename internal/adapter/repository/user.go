package repository

import (
	"boilerplate-go-architecture-hexagonal/internal/core/model"
	portRepository "boilerplate-go-architecture-hexagonal/internal/core/port/repository"
	"context"
	"errors"

	"github.com/uptrace/bun"
)

type User struct {
	bun.BaseModel `bun:"table:user"`

	Name string `bun:"name"`
	Cpf  string `bun:"cpf"`
}

func toUserDB(u model.User) *User {
	return &User{
		Name: u.Name,
		Cpf:  u.Cpf,
	}
}

type UserRepositoryAdapter struct {
	db bun.IDB
}

func NewUserRepositoryAdapter(db bun.IDB) portRepository.UserRepository {
	return &UserRepositoryAdapter{
		db: db,
	}
}

func (r *UserRepositoryAdapter) Create(ctx context.Context, user model.User) error {
	_, err := r.db.NewInsert().Model(toUserDB(user)).Exec(ctx)
	if err != nil {
		return errors.Join(errors.New("error in create user"), err)
	}

	return nil
}
