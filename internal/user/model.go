package user

import "time"

type User struct {
	ID           int64
	Username     string
	DisplayName  string
	AvatarURL    string
	PasswordHash string
	CreatedAt    time.Time
}

type RegisterInput struct {
	Username    string
	Password    string
	DisplayName string
}
