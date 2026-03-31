package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"gamerant/backend/internal/config"
	"gamerant/backend/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)


type authService struct {
	cfg       *config.Config
	userRepo  domain.UserRepository
	tokenRepo domain.RefreshTokenRepository
}

func NewAuthService(cfg *config.Config, userRepo domain.UserRepository, tokenRepo domain.RefreshTokenRepository) domain.AuthService {
	return &authService{
		cfg:       cfg,
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
	}
}

func (s *authService) Register(ctx context.Context, email, password string) error {
	_, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil {
		return domain.ErrUserExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	user := &domain.User{
		Email:        email,
		PasswordHash: string(hash),
	}
	return s.userRepo.Create(ctx, user)
}

func (s *authService) Login(ctx context.Context, email, password string) (*domain.Tokens, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, domain.ErrInvalidCreds
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, domain.ErrInvalidCreds
	}

	return s.issueTokens(ctx, user)
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (*domain.Tokens, error) {
	if refreshToken == "" {
		return nil, domain.ErrInvalidToken
	}

	hash := hashToken(refreshToken)
	tokenRecord, err := s.tokenRepo.GetByTokenHash(ctx, hash)
	if err != nil {
		return nil, domain.ErrInvalidToken
	}

	user, err := s.userRepo.GetByID(ctx, tokenRecord.UserID)
	if err != nil {
		return nil, domain.ErrInvalidToken
	}

	_ = s.tokenRepo.DeleteByTokenHash(ctx, hash)

	return s.issueTokens(ctx, user)
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	hash := hashToken(refreshToken)
	return s.tokenRepo.DeleteByTokenHash(ctx, hash)
}

func (s *authService) UpdateMe(ctx context.Context, userID int64, email *string, password *string) (*domain.User, error) {
	if email == nil && password == nil {
		return nil, fmt.Errorf("no changes provided")
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, domain.ErrNotFound
	}

	if email != nil {
		if *email == "" {
			return nil, fmt.Errorf("email required")
		}
		if user.Email != *email {
			existing, err := s.userRepo.GetByEmail(ctx, *email)
			if err == nil && existing != nil && existing.ID != userID {
				return nil, domain.ErrUserExists
			}
			user, err = s.userRepo.UpdateEmail(ctx, userID, *email)
			if err != nil {
				return nil, err
			}
		}
	}

	if password != nil {
		if len(*password) < 6 {
			return nil, fmt.Errorf("password must be at least 6 characters")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("hash password: %w", err)
		}
		if err := s.userRepo.UpdatePasswordHash(ctx, userID, string(hash)); err != nil {
			return nil, err
		}
	}

	updated, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *authService) DeleteMe(ctx context.Context, userID int64) error {
	_ = s.tokenRepo.DeleteByUserID(ctx, userID)
	if err := s.userRepo.Delete(ctx, userID); err != nil {
		return err
	}
	return nil
}

func (s *authService) issueTokens(ctx context.Context, user *domain.User) (*domain.Tokens, error) {
	accessToken, err := s.createAccessToken(user.ID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := generateToken()
	if err != nil {
		return nil, err
	}

	hash := hashToken(refreshToken)
	expiresAt := time.Now().Add(s.cfg.JWTRefreshTTL)
	tokenRecord := &domain.RefreshToken{
		UserID:    user.ID,
		TokenHash: hash,
		ExpiresAt: expiresAt,
	}
	if err := s.tokenRepo.Create(ctx, tokenRecord); err != nil {
		return nil, err
	}

	return &domain.Tokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user,
	}, nil
}

func (s *authService) createAccessToken(userID int64) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(s.cfg.JWTAccessTTL).Unix(),
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
