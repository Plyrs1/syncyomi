package auth

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/SyncYomi/SyncYomi/internal/domain"
	"github.com/SyncYomi/SyncYomi/internal/logger"
	"github.com/SyncYomi/SyncYomi/pkg/argon2id"
)

type mockUserRepo struct {
	userCount int
	user      *domain.User
	updated   *domain.User
	updateErr error
	mu        sync.Mutex
	resets    map[string]domain.PasswordResetCode
}

func (m *mockUserRepo) GetUserCount(ctx context.Context) (int, error) {
	return m.userCount, nil
}

func (m *mockUserRepo) FindByUsername(ctx context.Context, username string) (*domain.User, error) {
	if m.user != nil && m.user.Username == username {
		return m.user, nil
	}
	return nil, nil
}

func (m *mockUserRepo) CreateUser(ctx context.Context, user domain.User) error {
	return nil
}

func (m *mockUserRepo) UpdateUser(ctx context.Context, user domain.User) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	m.updated = &user
	return nil
}

func (m *mockUserRepo) GetPasswordReset(ctx context.Context, username string) (*domain.PasswordResetCode, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if code, ok := m.resets[username]; ok {
		return &code, nil
	}
	return nil, nil
}

func (m *mockUserRepo) UpsertPasswordReset(ctx context.Context, reset domain.PasswordResetCode) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.resets[reset.Username] = reset
	return nil
}

func (m *mockUserRepo) DeletePasswordReset(ctx context.Context, username string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.resets, username)
	return nil
}

func TestService_PasswordReset(t *testing.T) {
	oldHash, err := argon2id.CreateHash("oldpass", argon2id.DefaultParams)
	if err != nil {
		t.Fatal(err)
	}
	u := &domain.User{
		ID:       1,
		Username: "resetuser",
		Password: oldHash,
	}
	repo := &mockUserRepo{
		userCount: 1,
		user:      u,
		resets:    make(map[string]domain.PasswordResetCode),
	}
	svc := NewService(logger.Mock(), repo).(*service)

	t.Run("non-existent user returns success for code request", func(t *testing.T) {
		err := svc.ResetPassword(context.Background(), domain.PasswordResetRequest{
			Username: "unknown",
		})
		if err != nil {
			t.Fatalf("expected success to prevent enumeration, got %v", err)
		}
	})

	t.Run("code only or password only is rejected", func(t *testing.T) {
		if err := svc.ResetPassword(context.Background(), domain.PasswordResetRequest{
			Username: "resetuser",
			Code:     "abc",
		}); err == nil {
			t.Fatal("expected error when password is missing")
		}
		if err := svc.ResetPassword(context.Background(), domain.PasswordResetRequest{
			Username: "resetuser",
			Password: "newpass",
		}); err == nil {
			t.Fatal("expected error when code is missing")
		}
	})

	t.Run("issue code then complete reset", func(t *testing.T) {
		err := svc.ResetPassword(context.Background(), domain.PasswordResetRequest{
			Username: "resetuser",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		entry, err := repo.GetPasswordReset(context.Background(), "resetuser")
		if err != nil || entry == nil {
			t.Fatal("expected reset code to be stored")
		}

		// Wrong code must fail without consuming a still-valid code
		err = svc.ResetPassword(context.Background(), domain.PasswordResetRequest{
			Username: "resetuser",
			Code:     "wrongcode",
			Password: "newpass",
		})
		if err == nil {
			t.Fatal("expected confirmation to fail with wrong code")
		}

		stillPresent, err := repo.GetPasswordReset(context.Background(), "resetuser")
		if err != nil || stillPresent == nil {
			t.Fatal("expected reset code to remain after wrong attempt")
		}

		// Issue a second time while valid: must reuse same code
		err = svc.ResetPassword(context.Background(), domain.PasswordResetRequest{
			Username: "resetuser",
		})
		if err != nil {
			t.Fatalf("unexpected error on second issue request: %v", err)
		}

		secondEntry, err := repo.GetPasswordReset(context.Background(), "resetuser")
		if err != nil || secondEntry == nil {
			t.Fatal("expected reset code to still exist")
		}
		if secondEntry.Code != entry.Code {
			t.Fatalf("expected code to be reused: got %s, want %s", secondEntry.Code, entry.Code)
		}

		err = svc.ResetPassword(context.Background(), domain.PasswordResetRequest{
			Username: "resetuser",
			Code:     entry.Code,
			Password: "newpass",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		stillPresent, err = repo.GetPasswordReset(context.Background(), "resetuser")
		if err != nil || stillPresent != nil {
			t.Fatal("expected reset code to be consumed after successful confirm")
		}

		if repo.updated == nil {
			t.Fatal("expected user to be updated")
		}
		if repo.updated.Password == oldHash {
			t.Error("expected password hash to be updated")
		}
	})

	t.Run("expired code gets deleted on check/issue and can be re-issued", func(t *testing.T) {
		repo.updated = nil
		repo.resets = make(map[string]domain.PasswordResetCode)

		// Create expired code
		expiredCode := domain.PasswordResetCode{
			Username:  "resetuser",
			Code:      "expiredcode",
			ExpiresAt: time.Now().Add(-1 * time.Minute),
		}
		_ = repo.UpsertPasswordReset(context.Background(), expiredCode)

		// Requesting complete reset with expired code should fail and delete the code
		err := svc.ResetPassword(context.Background(), domain.PasswordResetRequest{
			Username: "resetuser",
			Code:     "expiredcode",
			Password: "newpass",
		})
		if err == nil {
			t.Fatal("expected confirmation to fail with expired code")
		}

		stillPresent, err := repo.GetPasswordReset(context.Background(), "resetuser")
		if err != nil || stillPresent != nil {
			t.Fatal("expected expired reset code to be deleted after validation attempt")
		}

		// Re-issue code after it has been deleted
		err = svc.ResetPassword(context.Background(), domain.PasswordResetRequest{
			Username: "resetuser",
		})
		if err != nil {
			t.Fatalf("expected code reissue to succeed, got %v", err)
		}

		newEntry, err := repo.GetPasswordReset(context.Background(), "resetuser")
		if err != nil || newEntry == nil {
			t.Fatal("expected new reset code to be stored")
		}
		if newEntry.Code == "expiredcode" {
			t.Fatal("expected new code, not the expired one")
		}
	})

	t.Run("update failure leaves reset code intact", func(t *testing.T) {
		repo.updated = nil
		repo.resets = make(map[string]domain.PasswordResetCode)
		repo.updateErr = errors.New("db down")

		err := svc.ResetPassword(context.Background(), domain.PasswordResetRequest{
			Username: "resetuser",
		})
		if err != nil {
			t.Fatalf("issue code: %v", err)
		}
		entry, err := repo.GetPasswordReset(context.Background(), "resetuser")
		if err != nil || entry == nil {
			t.Fatal("expected reset code")
		}

		err = svc.ResetPassword(context.Background(), domain.PasswordResetRequest{
			Username: "resetuser",
			Code:     entry.Code,
			Password: "newpass",
		})
		if err == nil {
			t.Fatal("expected update failure")
		}

		still, err := repo.GetPasswordReset(context.Background(), "resetuser")
		if err != nil || still == nil {
			t.Fatal("expected code to remain after failed password update")
		}
		if still.Code != entry.Code {
			t.Fatal("expected same code to remain")
		}
		repo.updateErr = nil
	})
}
