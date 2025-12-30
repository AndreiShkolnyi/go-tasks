package model

import "time"

type Task struct {
	ID          int
	Title       string `binding:"required"`
	Description string `binding:"required"`
	UserID      int
	CreatedAt   time.Time `binding:"required"`
	UpdatedAt   time.Time `binding:"required"`
	DeletedAt   time.Time `binding:"required"`
}
