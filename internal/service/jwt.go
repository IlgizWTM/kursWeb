package service

import (
	"errors"

	"gamerant/backend/internal/config"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidAccessToken = errors.New("invalid access token")

type JWTService struct {
	cfg *config.Config
}

func NewJWTService(cfg *config.Config) *JWTService {
	return &JWTService{cfg: cfg}
}

func (s *JWTService) ParseAccessToken(tokenString string) (int64, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidAccessToken
		}
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil {
		return 0, ErrInvalidAccessToken
	}
	if !token.Valid {
		return 0, ErrInvalidAccessToken
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, ErrInvalidAccessToken
	}
	sub, ok := claims["sub"].(float64)
	if !ok {
		return 0, ErrInvalidAccessToken
	}
	return int64(sub), nil
}
