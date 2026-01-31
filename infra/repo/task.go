package repo

import (
	"context"
	"errors"

	"github.com/robiuzzaman4/nano/internal/domain"

	"github.com/jackc/pgx/v5"
)

type taskRepo struct {
	conn *pgx.Conn
}

func NewTaskRepo(conn *pgx.Conn) *taskRepo {
	return &taskRepo{
		conn: conn,
	}
}

// === create task repo ===
func (r *taskRepo) Create(ctx context.Context, t *domain.Task) error {
	query := `INSERT INTO tasks (user_id, title, description, status) 
              VALUES ($1, $2, $3, $4)
			  RETURNING id, created_at`

	err := r.conn.QueryRow(ctx, query, t.UserID, t.Title, t.Description, t.Status).Scan(&t.ID, &t.CreatedAt)
	return err
}

// === get all task repo ===
func (r *taskRepo) GetAll(ctx context.Context) ([]*domain.Task, error) {
	query := `SELECT id, user_id, title, description, status, created_at FROM tasks`

	rows, err := r.conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		t := &domain.Task{}
		err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// === get task by id repo ===
func (r *taskRepo) GetById(ctx context.Context, id int) (*domain.Task, error) {
	t := &domain.Task{}

	query := `SELECT id, title, description, status, created_at FROM tasks WHERE id = $1`

	err := r.conn.QueryRow(ctx, query, id).Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return t, nil
}

// === get user specific tasks ===
func (r *taskRepo) GetUserTasks(ctx context.Context, userID int) ([]*domain.Task, error) {
	query := `SELECT id, user_id, title, description, status, created_at 
              FROM tasks 
              WHERE user_id = $1`

	rows, err := r.conn.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		t := &domain.Task{}
		err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// === update task repo ===
func (r *taskRepo) Update(ctx context.Context, id int, t *domain.Task) error {
	query := `UPDATE tasks 
              SET title = $1, description = $2 
              WHERE id = $3 AND user_id = $4`

	result, err := r.conn.Exec(ctx, query, t.Title, t.Description, id, t.UserID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errors.New("Task not found or unauthorized")
	}

	return nil
}

// === delete task repo ===
func (r *taskRepo) Delete(ctx context.Context, id int, userID int) error {
	query := `DELETE FROM tasks WHERE id = $1 AND user_id = $2`

	result, err := r.conn.Exec(ctx, query, id, userID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.New("Task not found or unauthorized")
	}

	return nil
}

// === update status ===
func (r *taskRepo) UpdateStatus(ctx context.Context, id int, userId int, status domain.TaskStatus) error {
	query := `UPDATE tasks 
              SET status = $1 
              WHERE id = $2 AND user_id = $3`

	result, err := r.conn.Exec(ctx, query, status, id, userId)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errors.New("Task not found or unauthorized")
	}

	return nil
}
