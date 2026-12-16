package booking

import "net/http"

type Handler struct {
	svc *Service
}

func NewHandler(bookingService Service) *Handler {
	return &Handler{
		svc: &bookingService,
	}
}

func (h *Handler) GetMine(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) Reschedule(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) GetBookingByIDFromOrg(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) GetAllOrgBookings(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) Reject(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) Approve(w http.ResponseWriter, r *http.Request) {

}
