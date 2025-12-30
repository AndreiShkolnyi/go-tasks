package service

import (
	"context"
	"errors"

	"github.com/AndreiShkolnyi/crud-api/internal/cache"
	"github.com/AndreiShkolnyi/crud-api/internal/model"
	"github.com/AndreiShkolnyi/crud-api/internal/repository"
	"github.com/AndreiShkolnyi/crud-api/internal/utils"
)

type UserService struct {
	repo  repository.UserRepositoryInterface
	cache cache.Cache
}

func NewUserService(repo repository.UserRepositoryInterface, cache cache.Cache) UserServiceInterface {
	return &UserService{repo: repo, cache: cache}
}

func (s *UserService) GetByID(context context.Context, id int64) (*model.User, error) {
	user, err := s.repo.GetByID(context, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) Create(context context.Context, name, email, password string) (*model.User, error) {
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.Create(context, name, email, hashedPassword)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) ValidateCredentials(context context.Context, email, password string) (int64, error) {
	hashedPassword, userId, err := s.repo.GetByEmail(context, email)
	if err != nil {
		return 0, errors.New("invalid email")
	}

	passwordIsValid := utils.CheckPasswordHash(password, hashedPassword)

	if !passwordIsValid {
		return 0, errors.New("invalid password")
	}

	return userId, nil
}
