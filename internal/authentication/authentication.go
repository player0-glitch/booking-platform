package authentication

import (
	"booking-platform/internal/database"
	"booking-platform/internal/sessions"

	chi "github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

type Module struct {
	service *Service
	handler *Handler
}

type Params struct {
	DB                  *gorm.DB
	UserReaderInterface UserReaderInterface
	SessionManager      *sessions.Manager
	JWTGenerator        jwtTokenGenerator
}

func (m *Module) Name() string {
	return "Auth Module"
}

func New(params Params) *Module {
	// Transactor for db transactions
	trx := database.NewGormTransactor(params.DB)
	// Password Repo Interface
	passwordRepo := NewPasswordRepository(params.DB)
	// Service
	svc := NewService(
		params.UserReaderInterface,
		params.JWTGenerator,
		passwordRepo,
		trx)

	return &Module{
		service: svc,
		handler: NewHandler(svc, params.SessionManager),
	}
}

func (m *Module) RegisterRoutes(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", m.handler.Login)
		r.Post("/logout", m.handler.Logout)

		r.Group(func(protected chi.Router) {
			protected.Post("/password/reset", m.handler.RequestPasswordReset)
			protected.Post("/password", m.handler.ResetPassword)
		})
	})
}
