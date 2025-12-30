package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/AndreiShkolnyi/crud-api/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

func (r *TaskRepository) GetByID(ctx context.Context, id int64) (*model.Task, error) {
	const query = `
			SELECT id, title, description, created_at, updated_at, deleted_at
			FROM public.tasks
			WHERE id = $1`

	var task model.Task
	var updatedAt, deletedAt sql.NullTime

	err := r.pool.QueryRow(ctx, query, id).Scan(&task.ID, &task.Title, &task.Description, &task.CreatedAt, &updatedAt, &deletedAt)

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

func (r *TaskRepository) CreateTask(ctx context.Context, task *model.Task) error {
	const query = `
	INSERT INTO tasks
	(title, description)
	VALUES ($1, $2)
	RETURNING id, created_at`

	return r.pool.QueryRow(ctx, query, task.Title, task.Description).Scan(&task.ID, &task.CreatedAt)
}

func (r *TaskRepository) GetAll(ctx context.Context) ([]model.Task, error) {
	const query = `
	SELECT id, title, description, created_at, updated_at, deleted_at
	FROM tasks
	ORDER BY created_at DESC`

	var tasks []model.Task

	rows, err := r.pool.Query(ctx, query)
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
