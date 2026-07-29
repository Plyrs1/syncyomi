package user

import (
	"context"
	"github.com/SyncYomi/SyncYomi/internal/domain"
	"github.com/SyncYomi/SyncYomi/pkg/errors"
)

type Service interface {
	GetUserCount(ctx context.Context) (int, error)
	FindByUsername(ctx context.Context, username string) (*domain.User, error)
	CreateUser(ctx context.Context, user domain.User) error
	UpdateUser(ctx context.Context, user domain.User) error
	GetPasswordReset(ctx context.Context, username string) (*domain.PasswordResetCode, error)
	UpsertPasswordReset(ctx context.Context, reset domain.PasswordResetCode) error
	DeletePasswordReset(ctx context.Context, username string) error
}

type service struct {
	repo domain.UserRepo
}

func NewService(repo domain.UserRepo) Service {
	return &service{
		repo: repo,
	}
}

func (s *service) GetUserCount(ctx context.Context) (int, error) {
	return s.repo.GetUserCount(ctx)
}

func (s *service) FindByUsername(ctx context.Context, username string) (*domain.User, error) {
	return s.repo.FindByUsername(ctx, username)
}

func (s *service) CreateUser(ctx context.Context, newUser domain.User) error {
	userCount, err := s.repo.GetUserCount(ctx)
	if err != nil {
		return err
	}

	if userCount > 0 {
		return errors.New("only 1 user account is supported at the moment")
	}

	return s.repo.Store(ctx, newUser)
}

func (s *service) UpdateUser(ctx context.Context, user domain.User) error {
	return s.repo.Update(ctx, user)
}

func (s *service) GetPasswordReset(ctx context.Context, username string) (*domain.PasswordResetCode, error) {
	return s.repo.GetPasswordReset(ctx, username)
}

func (s *service) UpsertPasswordReset(ctx context.Context, reset domain.PasswordResetCode) error {
	return s.repo.UpsertPasswordReset(ctx, reset)
}

func (s *service) DeletePasswordReset(ctx context.Context, username string) error {
	return s.repo.DeletePasswordReset(ctx, username)
}
