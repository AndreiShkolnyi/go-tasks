package repository

import (
	"context"

	"github.com/AndreiShkolnyi/crud-api/internal/model"
)

type TaskRepositoryInterface interface {
	GetByID(ctx context.Context, id int64) (*model.Task, error)
	Create(ctx context.Context, task *model.Task) error
	GetAll(ctx context.Context) ([]model.Task, error)
	Update(ctx context.Context, task *model.Task) error
	Delete(ctx context.Context, id int64) error
}

type UserRepositoryInterface interface {
	Create(ctx context.Context, name, email, password string) (*model.User, error)
	GetByID(ctx context.Context, id int64) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (string, int64, error)
}
