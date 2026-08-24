package customer

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/chethanmayanna/marketplace-saas/backend/internal/auth"
	"github.com/golang-jwt/jwt/v5"
)

type Service struct {
	repository RepositoryInterface
	jwtSecret  []byte
}

func NewService(
	repository RepositoryInterface,
	jwtSecret string,
) *Service {
	return &Service{
		repository: repository,
		jwtSecret:  []byte(jwtSecret),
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

	passwordHash := auth.HashPassword(request.Password)
	if passwordHash == "" {
		return nil, fmt.Errorf("hash password")
	}

	return s.repository.Create(
		ctx,
		request.Email,
		passwordHash,
		request.FirstName,
		request.LastName,
	)
}

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (*Customer, *LoginResponse, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)

	if email == "" || password == "" {
		return nil, nil, fmt.Errorf("invalid email or password")
	}

	customer, passwordHash, err := s.repository.FindByEmail(ctx, email)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid email or password")
	}

	if customer.Status != "active" {
		return nil, nil, fmt.Errorf("invalid email or password")
	}

	if !auth.VerifyPassword(password, passwordHash) {
		return nil, nil, fmt.Errorf("invalid email or password")
	}

	const expiresIn = time.Hour

	now := time.Now()

	claims := jwt.MapClaims{
		"sub":   customer.ID,
		"email": customer.Email,
		"type":  "customer",
		"iat":   now.Unix(),
		"exp":   now.Add(expiresIn).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return nil, nil, fmt.Errorf("sign access token: %w", err)
	}

	return customer, &LoginResponse{
		AccessToken: signedToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(expiresIn.Seconds()),
	}, nil
}

type LoginResponse struct {
	AccessToken string `json:"accessToken"`
	TokenType   string `json:"tokenType"`
	ExpiresIn   int64  `json:"expiresIn"`
}
