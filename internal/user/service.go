package user

import (
	"context"
	"errors"
	"strings"

	"im-course-lab/internal/auth"
)

var (
	ErrInvalidUsername = errors.New("username must contain at least 3 characters")
	ErrWeakPassword    = errors.New("password must contain at least 8 characters")
)

type Store interface {
	Create(ctx context.Context, u User) (User, error)
	FindByUsername(ctx context.Context, username string) (User, error)
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (User, error) {
	username := strings.TrimSpace(in.Username)
	if len(username) < 3 {
		return User{}, ErrInvalidUsername
	}
	if len(in.Password) < 8 {
		return User{}, ErrWeakPassword
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return User{}, err
	}
	displayName := strings.TrimSpace(in.DisplayName)
	if displayName == "" {
		displayName = username
	}
	return s.store.Create(ctx, User{
		Username:     username,
		DisplayName:  displayName,
		PasswordHash: hash,
	})
}

func (s *Service) Authenticate(ctx context.Context, username, password string) (User, error) {
	u, err := s.store.FindByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		return User{}, err
	}
	if err := auth.CheckPassword(password, u.PasswordHash); err != nil {
		return User{}, err
	}
	return u, nil
}
