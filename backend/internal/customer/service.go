package customer

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repository RepositoryInterface
}

func NewService(repository RepositoryInterface) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) Register(
	ctx context.Context,
	request RegisterCustomerRequest,
) (*Customer, error) {
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	request.Password = strings.TrimSpace(request.Password)
	request.FirstName = strings.TrimSpace(request.FirstName)
	request.LastName = strings.TrimSpace(request.LastName)

	if request.Email == "" {
		return nil, fmt.Errorf("email is required")
	}

	if request.Password == "" {
		return nil, fmt.Errorf("password is required")
	}

	if len(request.Password) < 8 {
		return nil, fmt.Errorf("password must be at least 8 characters")
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(request.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	return s.repository.Create(
		ctx,
		request.Email,
		string(passwordHash),
		request.FirstName,
		request.LastName,
	)
}

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (*Customer, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)

	if email == "" {
		return nil, "", fmt.Errorf("email is required")
	}

	if password == "" {
		return nil, "", fmt.Errorf("password is required")
	}

	customer, passwordHash, err := s.repository.FindByEmail(
		ctx,
		email,
	)
	if err != nil {
		return nil, "", fmt.Errorf("invalid email or password")
	}

	if customer.Status != "active" {
		return nil, "", fmt.Errorf("customer is not active")
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(passwordHash),
		[]byte(password),
	); err != nil {
		return nil, "", fmt.Errorf("invalid email or password")
	}

	return customer, passwordHash, nil
}
