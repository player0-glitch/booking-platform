// Package user
package user

import (
	"booking-platform/internal/core"
	"net/http"

	chi "github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RBACMiddleware interface {
	RequirePermission(permission core.PermissionKey,
		scopeResolver ...func(*http.Request) (*uuid.UUID, error),
	) func(http.Handler) http.Handler
}

type authNMiddleware interface {
	RequiresAuthentication(next http.Handler) http.Handler
}

type anonymousMiddleware interface {
	EnsureAnonymous(next http.Handler) http.Handler
}

// ModuleParams externel dependencies (like from the core app) needed by
// this module
type ModuleParams struct {
	DB             *gorm.DB
	Authentication authNMiddleware
	Authorisation  RBACMiddleware
	Anonymous      anonymousMiddleware
}

type Module struct {
	service *Service
	handler *Handler

	// Authenticate *Middleware
	authenticate  authNMiddleware
	authorisation RBACMiddleware
	anonymous     anonymousMiddleware
}

// Name Implement the applications's Module interface
func (m *Module) Name() string {
	return "User Module"
}

func NewModule(params ModuleParams) *Module {
	// register repos
	userRepo := NewUserRepo(params.DB)
	userService := NewService(userRepo)
	// Controller Handler Same thing
	handler := NewHandler(userService)

	// Return the module to be plugged in
	return &Module{
		service:       userService,
		handler:       handler,
		authenticate:  params.Authentication,
		anonymous:     params.Anonymous,
		authorisation: params.Authorisation,
	}
}

func (m *Module) RegisterRoutes(router chi.Router) {
	router.Route("/users", func(browse chi.Router) {
		browse.Use(m.anonymous.EnsureAnonymous)
		// browse.Get("/me", m.handler.Me)
		browse.Post("/", m.handler.Create)

		browse.Group(func(r chi.Router) {
			r.Use(m.authenticate.RequiresAuthentication)
			r.Use(m.anonymous.EnsureAnonymous)

			r.Get("/{id}", m.handler.GetByID)
		})

		router.Group(func(protected chi.Router) {
			protected.Use(m.authenticate.RequiresAuthentication)
			//permission policy applied
			protected.With(m.authorisation.RequirePermission(
				core.PermissionOrganisationManage,
				core.GlobalScope))

			protected.Get("/all", m.handler.GetAll)
			protected.Delete("/{id}", m.handler.DeleteByID)
			protected.Delete("/{id}/soft", m.handler.SoftDeleteByID)
		})
	})
}
