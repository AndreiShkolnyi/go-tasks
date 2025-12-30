package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/AndreiShkolnyi/crud-api/internal/cache"
	"github.com/AndreiShkolnyi/crud-api/internal/model"
	"github.com/AndreiShkolnyi/crud-api/internal/repository"
)

type TaskService struct {
	repo  repository.TaskRepositoryInterface
	cache cache.Cache
}

func NewTaskService(repo repository.TaskRepositoryInterface, cache cache.Cache) TaskServiceInterface {
	return &TaskService{repo: repo, cache: cache}
}

func (s *TaskService) GetByID(ctx context.Context, id int64) (*model.Task, error) {
	if id == 0 {
		return nil, errors.New("id required")
	}

	cacheKey := fmt.Sprintf("task:%d", id)

	if data, err := s.cache.Get(ctx, cacheKey); err == nil {
		var task model.Task
		if json.Unmarshal(data, &task) == nil {
			return &task, nil
		}
	}

	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	if bytes, err := json.Marshal(task); err != nil {
		_ = s.cache.Set(ctx, cacheKey, bytes, 60)
	}

	return task, nil
}

func (s *TaskService) GetAll(ctx context.Context) ([]model.Task, error) {
	tasks, err := s.repo.GetAll(ctx)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	return tasks, nil
}

func (s *TaskService) Create(ctx context.Context, title, description string, userId int64) (*model.Task, error) {
	if title == "" || description == "" {
		return nil, errors.New("title and description required")
	}

	task := &model.Task{
		UserID:      userId,
		Title:       title,
		Description: description,
	}

	if err := s.repo.Create(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) Update(ctx context.Context, task *model.Task) error {
	err := s.repo.Update(ctx, task)
	if err != nil {
		return err
	}
	return nil
}

func (s *TaskService) Delete(ctx context.Context, id int64) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
