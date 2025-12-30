package service

import (
	"context"

	"github.com/AndreiShkolnyi/crud-api/internal/model"
)

type TaskServiceInterface interface {
	GetByID(ctx context.Context, id int64) (*model.Task, error)
	Create(ctx context.Context, title, description string, userId int64) (*model.Task, error)
	GetAll(ctx context.Context) ([]model.Task, error)
	Update(ctx context.Context, task *model.Task) error
	Delete(ctx context.Context, id int64) error
}

type UserServiceInterface interface {
	GetByID(ctx context.Context, id int64) (*model.User, error)
	Create(ctx context.Context, name, email, password string) (*model.User, error)
	ValidateCredentials(context context.Context, email, password string) (int64, error)
	//GetAll(ctx context.Context) ([]model.User, error)
	//Update(ctx context.Context, user *model.User) error
	//Delete(ctx context.Context, id int64) error
}
