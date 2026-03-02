package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"ruleshub/internal/config"
)

type AuthService struct {
	config config.AuthConfig
}

func NewAuthService(config config.AuthConfig) *AuthService {
	return &AuthService{
		config: config,
	}
}

func (s *AuthService) Login(username, password string) (string, error) {
	if username != s.config.Username || password != s.config.Password {
		return "", errors.New("invalid credentials")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})

	return token.SignedString([]byte(s.config.Secret))
}
