package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/argon2"
)

var ErrInvalidCredentials = errors.New("invalid email or password")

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

func (s *Service) Login(
	ctx context.Context,
	request LoginRequest,
) (*LoginResponse, error) {
	email := strings.TrimSpace(strings.ToLower(request.Email))

	if email == "" || request.Password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.repository.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}

		return nil, fmt.Errorf("find user: %w", err)
	}

	if user.Status != "active" {
		return nil, ErrInvalidCredentials
	}

	if !VerifyPassword(request.Password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	const expiresIn = time.Hour

	now := time.Now()

	claims := jwt.MapClaims{
		"sub":   user.ID,
		"email": user.Email,
		"iat":   now.Unix(),
		"exp":   now.Add(expiresIn).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	return &LoginResponse{
		AccessToken: signedToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(expiresIn.Seconds()),
	}, nil
}

func VerifyPassword(password string, encodedHash string) bool {
	parts := strings.Split(encodedHash, "$")

	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}

	var memory uint32
	var timeCost uint32
	var threads uint8

	if _, err := fmt.Sscanf(
		parts[3],
		"m=%d,t=%d,p=%d",
		&memory,
		&timeCost,
		&threads,
	); err != nil {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		timeCost,
		memory,
		threads,
		uint32(len(expectedHash)),
	)

	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1
}

func HashPassword(password string) string {
	const (
		memory   = 64 * 1024
		timeCost = 3
		threads  = 2
		saltLen  = 16
		keyLen   = 32
	)

	salt := make([]byte, saltLen)

	if _, err := rand.Read(salt); err != nil {
		return ""
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		timeCost,
		memory,
		threads,
		keyLen,
	)

	return fmt.Sprintf(
		"$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		memory,
		timeCost,
		threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	)
}
