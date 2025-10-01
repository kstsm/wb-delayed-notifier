package handler

import (
	"github.com/go-chi/chi/v5"
	"github.com/kstsm/wb-delayed-notifier/internal/service"
	"net/http"
)

type Router interface {
	NewRouter() http.Handler
}

type Handler struct {
	service service.ServiceI
}

func NewHandler(service service.ServiceI) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) NewRouter() http.Handler {
	r := chi.NewRouter()

	r.Post("/notify", h.CreateNotification)
	r.Get("/notify/{id}", h.GetNotificationStatus)
	r.Delete("/notify/{id}", h.CancelNotification)
	r.Get("/notifications", h.GetAllNotifications)

	r.Handle("/*", http.FileServer(http.Dir("./web/")))

	return r
}
