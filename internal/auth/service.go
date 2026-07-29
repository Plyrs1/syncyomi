package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"time"

	"github.com/SyncYomi/SyncYomi/internal/domain"
	"github.com/SyncYomi/SyncYomi/internal/logger"
	"github.com/SyncYomi/SyncYomi/internal/user"
	"github.com/SyncYomi/SyncYomi/pkg/argon2id"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

// Client-facing validation errors map to HTTP 400.
var (
	ErrEmptyUsername   = errors.New("empty username supplied")
	ErrIncompleteReset = errors.New("code and password are required to complete password reset")
	ErrInvalidReset    = errors.New("invalid or expired reset code")
)

type Service interface {
	GetUserCount(ctx context.Context) (int, error)
	Login(ctx context.Context, username, password string) (*domain.User, error)
	CreateUser(ctx context.Context, username, password string) error
	// ResetPassword: username only issues a code; username+code+password completes the reset.
	ResetPassword(ctx context.Context, req domain.PasswordResetRequest) error
}

type service struct {
	log     zerolog.Logger
	userSvc user.Service
}

func NewService(log logger.Logger, userSvc user.Service) Service {
	return &service{
		log:     log.With().Str("module", "auth").Logger(),
		userSvc: userSvc,
	}
}

func (s *service) GetUserCount(ctx context.Context) (int, error) {
	return s.userSvc.GetUserCount(ctx)
}

func (s *service) Login(ctx context.Context, username, password string) (*domain.User, error) {
	if username == "" || password == "" {
		return nil, errors.New("empty credentials supplied")
	}

	// find user
	u, err := s.userSvc.FindByUsername(ctx, username)
	if err != nil {
		s.log.Error().Err(err).Msgf("could not find user by username: %v", username)
		return nil, errors.Wrapf(err, "invalid login: %s", username)
	}

	if u == nil {
		return nil, errors.Errorf("invalid login: %s", username)
	}

	// compare password from request and the saved password
	match, err := argon2id.ComparePasswordAndHash(password, u.Password)
	if err != nil {
		return nil, errors.New("error checking credentials")
	}

	if !match {
		s.log.Error().Msg("bad credentials")
		return nil, errors.Errorf("invalid login: %s", username)
	}

	return u, nil
}

func (s *service) CreateUser(ctx context.Context, username, password string) error {
	if username == "" || password == "" {
		return errors.New("empty credentials supplied")
	}

	hashed, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return errors.New("failed to hash password")
	}

	newUser := domain.User{
		Username: username,
		Password: hashed,
	}
	if err := s.userSvc.CreateUser(ctx, newUser); err != nil {
		s.log.Error().Err(err).Msgf("could not create user: %v", username)
		return errors.New("failed to create new user")
	}

	return nil
}

func (s *service) ResetPassword(ctx context.Context, req domain.PasswordResetRequest) error {
	if req.Username == "" {
		return ErrEmptyUsername
	}

	// Username only → issue a verification code (logged to console).
	if req.Code == "" && req.Password == "" {
		return s.issueResetCode(ctx, req.Username)
	}

	// Completing a reset requires both code and new password.
	if req.Code == "" || req.Password == "" {
		return ErrIncompleteReset
	}

	return s.completeReset(ctx, req)
}

func (s *service) issueResetCode(ctx context.Context, username string) error {
	// Always succeed to avoid username enumeration.
	u, err := s.userSvc.FindByUsername(ctx, username)
	if err != nil {
		s.log.Error().Err(err).Msgf("ResetPassword: error searching for user %s", username)
		return nil
	}
	if u == nil {
		s.log.Debug().Msgf("ResetPassword: user %s not found (not creating code)", username)
		return nil
	}

	existing, err := s.userSvc.GetPasswordReset(ctx, username)
	if err != nil {
		s.log.Error().Err(err).Msgf("ResetPassword: error retrieving existing reset code for %s", username)
		return nil
	}

	if existing != nil && time.Now().Before(existing.ExpiresAt) {
		// reuse — re-log same code
		s.log.Info().Msgf("Password reset code for user %s: %s", username, existing.Code)
		return nil
	}

	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return errors.New("failed to generate verification code")
	}
	code := hex.EncodeToString(b)

	reset := domain.PasswordResetCode{
		Username:  username,
		Code:      code,
		ExpiresAt: time.Now().Add(15 * time.Minute),
	}

	if err := s.userSvc.UpsertPasswordReset(ctx, reset); err != nil {
		s.log.Error().Err(err).Msgf("ResetPassword: error saving reset code for %s", username)
		return errors.New("failed to save verification code")
	}

	s.log.Info().Msgf("Password reset code for user %s: %s", username, code)
	return nil
}

func (s *service) completeReset(ctx context.Context, req domain.PasswordResetRequest) error {
	existing, err := s.userSvc.GetPasswordReset(ctx, req.Username)
	if err != nil || existing == nil {
		return ErrInvalidReset
	}

	if time.Now().After(existing.ExpiresAt) {
		_ = s.userSvc.DeletePasswordReset(ctx, req.Username)
		return ErrInvalidReset
	}

	// Constant-time compare to avoid timing side-channels on the reset code.
	if subtle.ConstantTimeCompare([]byte(existing.Code), []byte(req.Code)) != 1 {
		return ErrInvalidReset
	}

	u, err := s.userSvc.FindByUsername(ctx, req.Username)
	if err != nil || u == nil {
		return errors.New("user not found")
	}

	hashed, err := argon2id.CreateHash(req.Password, argon2id.DefaultParams)
	if err != nil {
		return errors.New("failed to hash password")
	}

	// Update password first, then consume the code. If the update fails the code
	// remains valid so the user can retry. Concurrent confirms with the same
	// code set the same new password; consuming afterward is idempotent.
	if err := s.userSvc.UpdateUser(ctx, domain.User{
		ID:       u.ID,
		Username: u.Username,
		Password: hashed,
	}); err != nil {
		s.log.Error().Err(err).Msgf("could not update user password via reset: %v", req.Username)
		return errors.New("failed to update password")
	}

	if err := s.userSvc.DeletePasswordReset(ctx, req.Username); err != nil {
		// Password already changed; log and treat as success so the client is not stuck.
		s.log.Error().Err(err).Msgf("ResetPassword: password updated but failed to consume code for %s", req.Username)
	}

	return nil
}
