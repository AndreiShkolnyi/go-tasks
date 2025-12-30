package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/AndreiShkolnyi/crud-api/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	GetTaskByID = `
			SELECT id, title, description, created_at, updated_at, deleted_at
			FROM public.tasks
			WHERE id = $1`
	CreateTask = `
	INSERT INTO tasks
	(title, description, user_id)
	VALUES ($1, $2, $3)
	RETURNING id, created_at`
	GetAllTasks = `
	SELECT id, title, description, created_at, updated_at, deleted_at
	FROM tasks
	ORDER BY created_at DESC`
	UpdateTask = `UPDATE tasks SET title = $2, description = $3, updated_at = $4 WHERE id = $1`
	DeleteTask = `DELETE FROM tasks WHERE id = $1`
)

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) TaskRepositoryInterface {
	return &TaskRepository{pool: pool}
}

func (r *TaskRepository) GetByID(ctx context.Context, id int64) (*model.Task, error) {
	var task model.Task
	var updatedAt, deletedAt sql.NullTime

	err := r.pool.QueryRow(ctx, GetTaskByID, id).Scan(&task.ID, &task.Title, &task.Description, &task.CreatedAt, &updatedAt, &deletedAt)

	fmt.Print(err)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	if updatedAt.Valid {
		task.UpdatedAt = updatedAt.Time
	}
	if deletedAt.Valid {
		task.DeletedAt = deletedAt.Time
	}

	return &task, nil
}

func (r *TaskRepository) Create(ctx context.Context, task *model.Task) error {
	return r.pool.QueryRow(ctx, CreateTask, task.Title, task.Description, task.UserID).Scan(&task.ID, &task.CreatedAt)
}

func (r *TaskRepository) GetAll(ctx context.Context) ([]model.Task, error) {
	var tasks []model.Task

	rows, err := r.pool.Query(ctx, GetAllTasks)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var task model.Task
		var updatedAt, deletedAt sql.NullTime

		err = rows.Scan(&task.ID, &task.Title, &task.Description, &task.CreatedAt, &updatedAt, &deletedAt)
		if err != nil {
			return nil, err
		}
		if updatedAt.Valid {
			task.UpdatedAt = updatedAt.Time
		}
		if deletedAt.Valid {
			task.DeletedAt = deletedAt.Time
		}

		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *TaskRepository) Update(ctx context.Context, task *model.Task) error {
	var updatedAt = time.Now()

	_, err := r.pool.Exec(ctx, UpdateTask, task.ID, task.Title, task.Description, updatedAt)
	if err != nil {
		return err
	}
	return nil
}

func (r *TaskRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, DeleteTask, id)
	if err != nil {
		return err
	}
	return nil
}
