package aaa

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/penkovgd/testing-itmo-3/api/core"
)

var secretKey = []byte("something secret here") // token sign key
const adminRole = "superuser"                   // token subject

// Authentication, Authorization, Accounting
type AAA struct {
	users    map[string]string
	tokenTTL time.Duration
	log      *slog.Logger
}

func New(tokenTTL time.Duration, log *slog.Logger) (AAA, error) {
	const adminUser = "ADMIN_USER"
	const adminPass = "ADMIN_PASSWORD"
	user, ok := os.LookupEnv(adminUser)
	if !ok {
		return AAA{}, fmt.Errorf("could not get admin user from enviroment")
	}
	password, ok := os.LookupEnv(adminPass)
	if !ok {
		return AAA{}, fmt.Errorf("could not get admin password from enviroment")
	}

	return AAA{
		users:    map[string]string{user: password},
		tokenTTL: tokenTTL,
		log:      log,
	}, nil
}

func (a AAA) Login(name, password string) (string, error) {
	pass, ok := a.users[name]
	if !ok {
		return "", core.ErrInvalidCredentials
	}
	if password == pass {
		token, err := a.generateToken()
		if err != nil {
			return "", fmt.Errorf("login: %w", err)
		}
		return token, nil
	}
	return "", core.ErrInvalidCredentials
}

func (a AAA) Verify(tokenString string) error {
	token, err := jwt.Parse(
		tokenString,
		func(t *jwt.Token) (any, error) {
			return secretKey, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	switch {
	case token != nil && token.Valid:
		return nil
	case errors.Is(err, jwt.ErrSignatureInvalid):
		return fmt.Errorf("invalid token signature: %w", core.ErrInvalidToken)
	case errors.Is(err, jwt.ErrTokenExpired):
		return fmt.Errorf("token expired: %w", core.ErrInvalidToken)
	default:
		return core.ErrInvalidToken
	}
}

func (a AAA) generateToken() (string, error) {
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   adminRole,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(a.tokenTTL)),
	})
	signed, err := t.SignedString(secretKey)
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return signed, nil
}
