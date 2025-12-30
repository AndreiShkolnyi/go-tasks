package repository

import (
	"context"

	"github.com/AndreiShkolnyi/crud-api/internal/model"
)

type Repository interface {
	GetByID(ctx context.Context, id int64) (*model.Task, error)
	CreateTask(ctx context.Context, task *model.Task) error
	GetAll(ctx context.Context) ([]model.Task, error)
	Update(ctx context.Context, task *model.Task) error
	Delete(ctx context.Context, id int64) error
}
