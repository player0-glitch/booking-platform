// Package jwt is a standalone package strictly for jwt with claims separated.
// jwt store (Service) should not be tampered with
package jwt

import (
	"errors"
	"time"

	claims "booking-platform/internal/claims"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrInvalidToken = errors.New("invalid jwt token")
	ErrExpiredToken = errors.New("expired jwt token")
)

type Service struct {
	jwtSecret []byte
	issuer    string
}

func NewJWTService(jwtSecret string) *Service {
	issuer := "booking-platform-engine"
	return &Service{
		jwtSecret: []byte(jwtSecret),
		issuer:    issuer,
	}
}

func (s *Service) CreateNewToken(userID uuid.UUID) (string, error) {
	claims := claims.Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),
			NotBefore: jwt.NewNumericDate(time.Now()),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        userID.String(),
			Issuer:    s.issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *Service) ValidateToken(tokenString string) (*claims.Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString,
		&claims.Claims{}, func(token *jwt.Token) (any, error) {
			//we want to make sure we're using the same siging method
			//used when we created this token
			hmacMethod, ok := token.Method.(*jwt.SigningMethodHMAC)
			if !ok || hmacMethod != jwt.SigningMethodHS256 {
				return nil, ErrInvalidToken
			}

			//make sure the token is not empty
			if len(s.jwtSecret) == 0 {
				return nil, ErrInvalidToken
			}

			return s.jwtSecret, nil
		}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)

	if err != nil || !token.Valid {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*claims.Claims)
	if !ok {
		return nil, ErrInvalidToken
	}
	return claims, nil
}
