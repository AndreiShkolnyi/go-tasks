package service

import (
	"context"

	"github.com/AndreiShkolnyi/crud-api/internal/model"
)

type Service interface {
	GetByID(ctx context.Context, id int64) (*model.Task, error)
	Create(ctx context.Context, title, description string, userId int64) (*model.Task, error)
	GetAll(ctx context.Context) ([]model.Task, error)
	Update(ctx context.Context, task *model.Task) error
	Delete(ctx context.Context, id int64) error
}
