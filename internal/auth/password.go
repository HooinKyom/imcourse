package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var ErrNotImplemented = errors.New("TODO(course): implement this function")

func HashPassword(plain string) (string, error) {
	// TODO(course): use bcrypt.GenerateFromPassword.
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", ErrNotImplemented
	}
	return string(hash), nil
}

func CheckPassword(plain, hashed string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(plain))
}
