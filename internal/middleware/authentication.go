package middleware

import (
	"booking-platform/internal/claims"
	"booking-platform/internal/jwt"
	"booking-platform/internal/sessions"
	"net/http"
)

type JWTValidator interface {
	ValidateToken(token string) (*claims.Claims, error)
}
type Authentication struct {
	validator JWTValidator
	sess      *sessions.Manager
}

func NewAuthentication(validator JWTValidator, session *sessions.Manager) *Authentication {
	return &Authentication{
		validator: validator,
		sess:      session}
}

func (a *Authentication) RequireAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//make this string type-safe
		token, err := a.sess.GetJwtToken(r)
		if err != nil {
			http.Error(w, "unauthenticated", http.StatusUnauthorized)
			return
		}

		c, err := a.validator.ValidateToken(token)
		if err != nil {
			http.Error(w, "invalid or expired session", http.StatusUnauthorized)
			return
		}
		ctx := jwt.WithClaims(r.Context(), c)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
