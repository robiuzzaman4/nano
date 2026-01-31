package repo

import (
	"context"
	"fmt"
	"strings"

	"github.com/robiuzzaman4/nano/internal/domain"

	"github.com/jackc/pgx/v5"
)

type userRepo struct {
	conn *pgx.Conn
}

func NewUserRepo(conn *pgx.Conn) *userRepo {
	return &userRepo{
		conn: conn,
	}
}

// === create user repo ===
func (r *userRepo) Create(ctx context.Context, u *domain.User) error {

	query := `INSERT INTO users (name, role, email, password) 
              VALUES ($1, $2, $3, $4)
			  RETURNING id created_at`

	duplicateErrCode := "23505" // duplicate error code postgresql

	err := r.conn.QueryRow(ctx, query, u.Name, u.Role, u.Email, u.Password).Scan(&u.ID)

	if err != nil {
		if strings.Contains(err.Error(), duplicateErrCode) {
			return fmt.Errorf("The email %s is already taken", u.Email)
		}
		return err
	}
	return nil
}

// === get all user repo ===
func (r *userRepo) GetAll(ctx context.Context) ([]*domain.User, error) {
	query := `SELECT id, name, role, email, created_at FROM users`

	rows, err := r.conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		u := &domain.User{}
		err := rows.Scan(&u.ID, &u.Name, &u.Role, &u.Email, &u.CreatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

// === get user by id repo ===
func (r *userRepo) GetById(ctx context.Context, id int) (*domain.User, error) {
	u := &domain.User{}

	query := `SELECT id, name, role, email, created_at FROM users WHERE id = $1`

	err := r.conn.QueryRow(ctx, query, id).Scan(&u.ID, &u.Name, &u.Role, &u.Email, &u.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

// === update user repo ===
func (r *userRepo) Update(ctx context.Context, id int, u *domain.User) error {
	query := `UPDATE users SET name=$1, role=$2, email=$3 WHERE id=$4`
	_, err := r.conn.Exec(ctx, query, u.Name, u.Role, u.Email, id)
	return err
}

// === delete user repo ===
func (r *userRepo) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.conn.Exec(ctx, query, id)
	return err
}

// === get user by email (for login search)
func (r *userRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `SELECT id, name, email, password, role FROM users WHERE email = $1`
	var u domain.User
	err := r.conn.QueryRow(ctx, query, email).Scan(&u.ID, &u.Name, &u.Email, &u.Password, &u.Role)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
