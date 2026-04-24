package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	passwordcrypto "auth-core/internal/crypto"
	"auth-core/internal/token"
	autherrors "auth-core/pkg/errors"
	"auth-core/pkg/users"

	"github.com/google/uuid"
)

type Service struct {
	Users  users.Store
	Tokens *token.Manager
}

type Config struct {
	TokenSecret    string
	Issuer         string
	AccessTokenTTL time.Duration
}

func NewService(userStore users.Store, cfg Config) (*Service, error) {
	if userStore == nil {
		return nil, errors.New("user store is required")
	}

	if strings.TrimSpace(cfg.TokenSecret) == "" {
		return nil, errors.New("token secret is required")
	}

	if cfg.Issuer == "" {
		cfg.Issuer = "auth-core"
	}

	if cfg.AccessTokenTTL == 0 {
		cfg.AccessTokenTTL = time.Minute * 15
	}

	return &Service{
		Users: userStore,
		Tokens: &token.Manager{
			Secret:         cfg.TokenSecret,
			Issuer:         cfg.Issuer,
			AccessTokenTTL: cfg.AccessTokenTTL,
		},
	}, nil
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (*AuthResponse, error) {
	email := normalizeEmail(input.Email)

	if email == "" || input.Password == "" {
		return nil, autherrors.ErrInvalidCredentials
	}

	existingUser, err := s.Users.GetByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, autherrors.ErrUserAlreadyExists
	}

	if err != nil && !errors.Is(err, autherrors.ErrUserNotFound) {
		return nil, err
	}

	passwordHash, err := passwordcrypto.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	now := time.Now()

	user := users.User{
		ID:           uuid.NewString(),
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.Users.Create(ctx, user); err != nil {
		return nil, err
	}

	accessToken, err := s.Tokens.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		UserID:      user.ID,
		Email:       user.Email,
		AccessToken: accessToken,
	}, nil
}

func (s *Service) Login(ctx context.Context, input LoginInput) (*AuthResponse, error) {
	email := normalizeEmail(input.Email)

	if email == "" || input.Password == "" {
		return nil, autherrors.ErrInvalidCredentials
	}

	user, err := s.Users.GetByEmail(ctx, email)
	if err != nil {
		return nil, autherrors.ErrInvalidCredentials
	}

	ok := passwordcrypto.CheckPassword(input.Password, user.PasswordHash)
	if !ok {
		return nil, autherrors.ErrInvalidCredentials
	}

	accessToken, err := s.Tokens.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		UserID:      user.ID,
		Email:       user.Email,
		AccessToken: accessToken,
	}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
