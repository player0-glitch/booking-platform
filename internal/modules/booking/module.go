package booking

import (
	"booking-platform/internal/core"
	"booking-platform/internal/database"
	"net/http"

	chi "github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RBACMiddleware interface {
	RequirePermission(permission core.PermissionKey,
		scope ...func(*http.Request) (*uuid.UUID, error),
	) func(http.Handler) http.Handler
}

type AuthenticationMiddleware interface {
	RequiresAuthentication(next http.Handler) http.Handler
}

type AnonymousMiddleware interface {
	EnsureAnonymous(next http.Handler) http.Handler
}

type ModuleParams struct {
	DB                  *gorm.DB
	Transactor          database.TransactorInterface
	AuthMiddleware      AuthenticationMiddleware
	AnonymousMiddleware AnonymousMiddleware
	RBACMiddleware      RBACMiddleware
}

type Module struct {
	repo        *Repository
	svc         *Service
	handler     *Handler
	anonymousMW AnonymousMiddleware
	authorisor  AuthenticationMiddleware
	rbac        RBACMiddleware
}

func (m *Module) Name() string {
	return "Booking Module"
}
func NewModule(params ModuleParams) *Module {
	repo := NewRepository(params.DB)
	svc := NewService(repo, params.Transactor)

	return &Module{
		repo:        repo,
		svc:         svc,
		anonymousMW: params.AnonymousMiddleware,
		authorisor:  params.AuthMiddleware,
		rbac:        params.RBACMiddleware,
	}
}

func (m *Module) RegisterRoutes(bookings chi.Router) {
	bookings.Route("/bookings", func(booking chi.Router) {
		booking.Use(m.authorisor.RequiresAuthentication)
		//booking/mine -> booking.read.own
		booking.Get("/mine", m.handler.GetMine)
		booking.Patch("/{bookingID}/cancel", m.handler.Cancel)
		booking.Patch("/{bookingID}/reschedule", m.handler.Reschedule)
	})

	//should be under admin/
	bookings.Route("/admin/organisations/{organisationID}/bookings", func(org chi.Router) {
		//organisation/{id}/bookings/{bookingID} ->booking.read.org
		org.Group(func(bookings chi.Router) {
			bookings.With(m.rbac.RequirePermission(core.PermissionBookingReadOrg))
			bookings.Get("/{bookingID}", m.handler.GetBookingByIDFromOrg)
		})

		org.Group(func(bookings chi.Router) {
			bookings.With(m.rbac.RequirePermission(core.PermissionBookingManage))
			bookings.Get("/all", m.handler.GetAllOrgBookings)
			bookings.Patch("/{bookingID}/reject", m.handler.Reject)
			bookings.Patch("/{bookingID}/approve", m.handler.Approve)
		})
	})
}
