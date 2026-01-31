package service

import (
	"context"
	"errors"
	"time"

	"github.com/robiuzzaman4/nano/internal/domain"
)

type TaskService struct {
	taskRepo domain.TaskRepo
}

func NewTaskService(taskRepo domain.TaskRepo) *TaskService {
	return &TaskService{
		taskRepo: taskRepo,
	}
}

func (s *TaskService) Create(ctx context.Context, t *domain.Task) error {
	if t.Title == "" {
		return errors.New("Title is required")
	}
	if t.Description == "" {
		return errors.New("Description is required")
	}

	t.CreatedAt = time.Now()
	return s.taskRepo.Create(ctx, t)
}

func (s *TaskService) GetAll(ctx context.Context) ([]*domain.Task, error) {
	return s.taskRepo.GetAll(ctx)
}

func (s *TaskService) GetById(ctx context.Context, id int) (*domain.Task, error) {
	return s.taskRepo.GetById(ctx, id)
}

func (s *TaskService) GetUserTasks(ctx context.Context, userID int) ([]*domain.Task, error) {
	return s.taskRepo.GetUserTasks(ctx, userID)
}

func (s *TaskService) Update(ctx context.Context, id int, t *domain.Task) error {
	return s.taskRepo.Update(ctx, id, t)
}

func (s *TaskService) Delete(ctx context.Context, id int, userID int) error {
	return s.taskRepo.Delete(ctx, id, userID)
}

func (s *TaskService) UpdateStatus(ctx context.Context, id int, userId int, status domain.TaskStatus) error {
	if status == "" {
		return errors.New("Status is required")
	}

	if status != "todo" && status != "in_progress" && status != "completed" {
		return errors.New("Status can be only: 'todo', 'in_progress' or 'completed'")
	}

	return s.taskRepo.UpdateStatus(ctx, id, userId, status)
}
