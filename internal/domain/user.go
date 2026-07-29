package domain

import (
	"context"
	"time"
)

type UserRepo interface {
	GetUserCount(ctx context.Context) (int, error)
	FindByUsername(ctx context.Context, username string) (*User, error)
	Store(ctx context.Context, user User) error
	Update(ctx context.Context, user User) error
	GetPasswordReset(ctx context.Context, username string) (*PasswordResetCode, error)
	UpsertPasswordReset(ctx context.Context, reset PasswordResetCode) error
	DeletePasswordReset(ctx context.Context, username string) error
}

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type PasswordResetCode struct {
	Username  string
	Code      string
	ExpiresAt time.Time
}

// PasswordResetRequest is used for both issuing a reset code and completing a reset.
// Username only → generate code (logged to server console).
// Username + Code + Password → validate code and set the new password.
type PasswordResetRequest struct {
	Username string `json:"username"`
	Code     string `json:"code,omitempty"`
	Password string `json:"password,omitempty"`
}
