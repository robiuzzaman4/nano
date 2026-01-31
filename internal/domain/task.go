package domain

import (
	"context"
	"time"
)

type TaskStatus string

const (
	Todo       TaskStatus = "todo"
	InProgress TaskStatus = "in_progress"
	Completed  TaskStatus = "completed"
)

type Task struct {
	ID          int        `json:"id"`
	UserID      int        `json:"user_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
}

type TaskRepo interface {
	Create(ctx context.Context, task *Task) error
	GetAll(ctx context.Context) ([]*Task, error)
	GetById(ctx context.Context, id int) (*Task, error)
	Update(ctx context.Context, id int, task *Task) error
	Delete(ctx context.Context, id int, userID int) error

	GetUserTasks(ctx context.Context, userID int) ([]*Task, error)
	UpdateStatus(ctx context.Context, id int, userId int, status TaskStatus) error
}
