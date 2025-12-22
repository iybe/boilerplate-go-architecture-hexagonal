package service

import (
	"boilerplate-go-architecture-hexagonal/internal/core/model"
	portRepository "boilerplate-go-architecture-hexagonal/internal/core/port/repository"
	"context"
)

type UserService struct {
	userR portRepository.UserRepository
}

func NewUserService(userR portRepository.UserRepository) *UserService {
	return &UserService{
		userR: userR,
	}
}

func (s *UserService) Create(ctx context.Context, user model.User) error {

	err := s.userR.Create(ctx, user)
	if err != nil {
		return err
	}

	return nil
}
