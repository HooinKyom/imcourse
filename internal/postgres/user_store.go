package postgres

import (
	"context"
	"errors"

	"im-course-lab/internal/user"
)

var ErrNotImplemented = errors.New("TODO(course): implement postgres store")

type UserStore struct{}

func NewUserStore() *UserStore {
	return &UserStore{}
}

func (s *UserStore) Create(ctx context.Context, u user.User) (user.User, error) {
	_ = ctx
	_ = u
	// TODO(course): INSERT users(username, display_name, password_hash) RETURNING ...
	return user.User{}, ErrNotImplemented
}

func (s *UserStore) FindByUsername(ctx context.Context, username string) (user.User, error) {
	_ = ctx
	_ = username
	// TODO(course): SELECT user by username.
	return user.User{}, ErrNotImplemented
}
