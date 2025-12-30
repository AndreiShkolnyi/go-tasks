package repository

import (
	"context"

	"github.com/AndreiShkolnyi/crud-api/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	CreateUser = `
	INSERT INTO users
	(name, email, password)
	VALUES ($1, $2, $3)
	RETURNING id, name, created_at`
	GetUserByID = `
	SELECT id, name, email, created_at
	FROM users
	WHERE id = $1`
	GetUserByEmail = `
	SELECT id, password
	FROM users
	WHERE email = $1`
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) UserRepositoryInterface {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, name, email, password string) (*model.User, error) {
	var user model.User

	err := r.pool.QueryRow(ctx, CreateUser, name, email, password).Scan(&user.ID, &user.Name, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	var user model.User

	err := r.pool.QueryRow(ctx, GetUserByID, id).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (string, int64, error) {
	var password string
	var id int64

	err := r.pool.QueryRow(ctx, GetUserByEmail, email).Scan(&id, &password)
	if err != nil {
		return "", 0, err
	}
	return password, id, nil
}
