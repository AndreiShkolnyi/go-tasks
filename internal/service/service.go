package service

import (
	"context"

	"github.com/AndreiShkolnyi/crud-api/internal/model"
)

type Service interface {
	GetByID(ctx context.Context, id int64) (*model.Task, error)
	CreateTask(ctx context.Context, title, description string) (*model.Task, error)
	GetAll(ctx context.Context) ([]model.Task, error)
}
