package service

import (
	"context"
	"errors"
	"time"

	"github.com/robiuzzaman4/nano/infra/config"
	"github.com/robiuzzaman4/nano/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo domain.UserRepo
}

func NewUserService(userRepo domain.UserRepo) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, error) {
	// find user
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", errors.New("User not found")
	}

	// verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("Invalid credentials")
	}

	// create JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // 1 day
	})

	// secret key
	cfg := config.GetConfig()

	tokenString, err := token.SignedString([]byte(cfg.JwtSecretKey))
	return tokenString, err
}

func (s *UserService) Create(ctx context.Context, u *domain.User) error {
	if u.Name == "" {
		return errors.New("Name is required")
	}
	if u.Email == "" {
		return errors.New("Email is required")
	}
	if u.Password == "" {
		return errors.New("Password is required")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	u.Password = string(hashedPassword)
	u.CreatedAt = time.Now()
	return s.userRepo.Create(ctx, u)
}

func (s *UserService) GetAll(ctx context.Context) ([]*domain.User, error) {
	return s.userRepo.GetAll(ctx)
}

func (s *UserService) GetById(ctx context.Context, id int) (*domain.User, error) {
	if id <= 0 {
		return nil, errors.New("Invalid user id")
	}
	return s.userRepo.GetById(ctx, id)
}

func (s *UserService) Update(ctx context.Context, id int, u *domain.User) error {
	return s.userRepo.Update(ctx, id, u)
}

func (s *UserService) Delete(ctx context.Context, id int) error {
	return s.userRepo.Delete(ctx, id)
}
