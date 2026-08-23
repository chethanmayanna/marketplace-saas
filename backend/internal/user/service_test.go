package user

import (
	"context"
	"strings"
	"testing"
)

type mockRepository struct {
	email        string
	passwordHash string
	firstName    string
	lastName     string
}

func (m *mockRepository) Create(
	ctx context.Context,
	email string,
	passwordHash string,
	firstName string,
	lastName string,
) (*User, error) {
	m.email = email
	m.passwordHash = passwordHash
	m.firstName = firstName
	m.lastName = lastName

	return &User{
		ID:        "test-user-id",
		Email:     email,
		FirstName: firstName,
		LastName:  lastName,
		Status:    "active",
	}, nil
}

func TestCreateUser(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	user, err := service.Create(context.Background(), CreateUserRequest{
		Email:     "  TEST@Example.COM  ",
		Password:  "super-secret-password",
		FirstName: "  Chethan ",
		LastName:  " Mayanna ",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.Email != "test@example.com" {
		t.Errorf("expected normalized email, got %q", user.Email)
	}

	if user.FirstName != "Chethan" {
		t.Errorf("expected trimmed first name, got %q", user.FirstName)
	}

	if user.LastName != "Mayanna" {
		t.Errorf("expected trimmed last name, got %q", user.LastName)
	}

	if repository.passwordHash == "" {
		t.Fatal("expected password hash to be generated")
	}

	if strings.Contains(repository.passwordHash, "super-secret-password") {
		t.Fatal("password must not be stored in plaintext")
	}

	if !strings.HasPrefix(repository.passwordHash, "$argon2id$") {
		t.Errorf("expected Argon2id hash, got %q", repository.passwordHash)
	}
}

func TestCreateUserRequiresEmail(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	_, err := service.Create(context.Background(), CreateUserRequest{
		Password: "super-secret-password",
	})

	if err == nil {
		t.Fatal("expected error when email is missing")
	}
}

func TestCreateUserRequiresPassword(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	_, err := service.Create(context.Background(), CreateUserRequest{
		Email: "test@example.com",
	})

	if err == nil {
		t.Fatal("expected error when password is missing")
	}
}

func TestCreateUserRejectsShortPassword(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	_, err := service.Create(context.Background(), CreateUserRequest{
		Email:    "test@example.com",
		Password: "short",
	})

	if err == nil {
		t.Fatal("expected error for short password")
	}
}
