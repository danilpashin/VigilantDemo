package auth

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const minimumSigningKeyLength = 32

func signingKey() ([]byte, error) {
	key := strings.TrimSpace(os.Getenv("JWT_KEY"))
	if len(key) < minimumSigningKeyLength {
		return nil, fmt.Errorf("JWT_KEY must be set and contain at least %d bytes", minimumSigningKeyLength)
	}
	return []byte(key), nil
}

func ValidateSigningKey() error {
	_, err := signingKey()
	return err
}

func GenerateToken(userID int) (string, error) {
	if userID <= 0 {
		return "", errors.New("invalid user id")
	}

	key, err := signingKey()
	if err != nil {
		return "", err
	}

	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(userID),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
}

func ValidateToken(tokenString string) (int, error) {
	key, err := signingKey()
	if err != nil {
		return 0, err
	}

	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return key, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !token.Valid || claims.ExpiresAt == nil {
		return 0, errors.New("invalid or expired token")
	}

	userID, err := strconv.Atoi(claims.Subject)
	if err != nil || userID <= 0 {
		return 0, errors.New("invalid token subject")
	}
	return userID, nil
}
