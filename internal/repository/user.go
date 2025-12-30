package repository

import (
	"context"

	"github.com/AndreiShkolnyi/crud-api/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, name, email, password string) (*model.User, error) {
	const query = `
	INSERT INTO users
	(name, email, password)
	VALUES ($1, $2, $3)
	RETURNING id, name, created_at`

	var user model.User

	err := r.pool.QueryRow(ctx, query, name, email, password).Scan(&user.ID, &user.Name, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	query := `
	SELECT id, name, email, created_at
	FROM users
	WHERE id = $1`

	var user model.User

	err := r.pool.QueryRow(ctx, query, id).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (string, int64, error) {
	query := `
	SELECT id, password
	FROM users
	WHERE email = $1`

	var password string
	var id int64

	err := r.pool.QueryRow(ctx, query, email).Scan(&id, &password)
	if err != nil {
		return "", 0, err
	}
	return password, id, nil
}
