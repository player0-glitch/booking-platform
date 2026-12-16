package authorisation

import (
	"booking-platform/internal/core"
	"booking-platform/internal/jwt"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type AuthorisationMiddleware struct {
	svc *Service
}

func NewAuthorisationMiddleware(service *Service) *AuthorisationMiddleware {
	return &AuthorisationMiddleware{
		svc: service,
	}
}

// RequirePermission applies RBAC using permission policies. Permission policies are scoped
// to either be global or organisation scoped
func (m *AuthorisationMiddleware) RequirePermission(
	permission core.PermissionKey,
	scope ...func(*http.Request) (*uuid.UUID, error),
) func(http.Handler) http.Handler {
	//default behavior is getting the organisation ID from the request URL
	//perhaps put it in the body
	resolver := organisationIDFromURL
	if len(scope) > 1 {
		panic("RequirePermission accepts at most 1 scope resolver")
	}
	if len(scope) == 1 && scope[0] != nil {
		resolver = scope[0]
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			userClaim, ok := jwt.ClaimsFromContext(r.Context())
			if !ok {
				http.Error(w, "unauthorised", http.StatusUnauthorized)
				return
			}
			orgID, err := resolver(r)
			if err != nil {
				http.Error(w, "invalid organisation", http.StatusBadRequest)
				return
			}
			allowed, err := m.svc.HasPermissions(r.Context(), userClaim.UserID, orgID, permission)
			if err != nil {
				http.Error(w, "unable to verify permission", http.StatusInternalServerError)
				return
			}

			if !allowed {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// TODO Retire this
func organisationIDFromURL(r *http.Request) (*uuid.UUID, error) {
	id := chi.URLParam(r, "organisationId")

	if id == "" {
		return nil, fmt.Errorf("organisation Id is required")
	}
	parsed, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}
