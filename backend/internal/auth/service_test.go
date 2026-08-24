package auth

import (
	"context"
	"testing"
)

type mockRepository struct {
	user *UserRecord
}

func (m *mockRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*UserRecord, error) {
	return m.user, nil
}

func TestLogin(t *testing.T) {
	repository := &mockRepository{
		user: &UserRecord{
			ID:           "user-123",
			Email:        "chethan@example.com",
			PasswordHash: "$argon2id$v=19$m=65536,t=3,p=4$6Xc2KTD9wa/IzGrXcze8wA$GXsgSQ6T/19BTwPw67AFiG2vhSaxPvrWWLIqHKSjyQE",
			Status:       "active",
		},
	}

	service := NewService(
		repository,
		"test-secret-key",
	)

	response, err := service.Login(
		context.Background(),
		LoginRequest{
			Email:    "chethan@example.com",
			Password: "TestPassword123!",
		},
	)

	if err != nil {
		t.Fatalf("expected successful login, got %v", err)
	}

	if response.AccessToken == "" {
		t.Fatal("expected access token")
	}

	if response.TokenType != "Bearer" {
		t.Errorf("expected Bearer token type, got %q", response.TokenType)
	}

	if response.ExpiresIn <= 0 {
		t.Error("expected positive expiration time")
	}
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	repository := &mockRepository{
		user: &UserRecord{
			ID:           "user-123",
			Email:        "chethan@example.com",
			PasswordHash: "$argon2id$v=19$m=65536,t=3,p=4$6Xc2KTD9wa/IzGrXcze8wA$GXsgSQ6T/19BTwPw67AFiG2vhSaxPvrWWLIqHKSjyQE",
			Status:       "active",
		},
	}

	service := NewService(
		repository,
		"test-secret-key",
	)

	_, err := service.Login(
		context.Background(),
		LoginRequest{
			Email:    "chethan@example.com",
			Password: "WrongPassword123!",
		},
	)

	if err != ErrInvalidCredentials {
		t.Fatalf("expected invalid credentials error, got %v", err)
	}
}
