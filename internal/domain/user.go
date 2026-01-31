package domain

import (
	"context"
	"time"
)

type UserRole string

const (
	AdminUser  UserRole = "admin"
	NormalUser UserRole = "user"
)

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Role      UserRole  `json:"role"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
	CreatedAt time.Time `json:"created_at"`
}

type UserRepo interface {
	Create(ctx context.Context, user *User) error
	GetAll(ctx context.Context) ([]*User, error)
	GetById(ctx context.Context, id int) (*User, error)
	Update(ctx context.Context, id int, user *User) error
	Delete(ctx context.Context, id int) error

	GetByEmail(ctx context.Context, email string) (*User, error)
}
