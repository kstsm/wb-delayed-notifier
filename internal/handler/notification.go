package handler

import (
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/gookit/slog"
	"github.com/kstsm/wb-delayed-notifier/internal/apperrors"
	"github.com/kstsm/wb-delayed-notifier/internal/dto"
	"github.com/kstsm/wb-delayed-notifier/internal/models"
	"github.com/kstsm/wb-delayed-notifier/internal/utils"
	"github.com/kstsm/wb-delayed-notifier/internal/validation"
	"net/http"
)

func (h *Handler) CreateNotification(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateNotifyRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Failed to decode request")
		return
	}

	if err := validation.ValidateCreateNotificationRequest(req.TelegramID, "telegram", req.Payload, req.SendAt); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.service.CreateNotification(r.Context(), req)
	if err != nil {
		slog.Warn("Failed to create notification", "error", err)
		utils.WriteError(w, http.StatusInternalServerError, "failed to create notification")
		return
	}

	utils.SendJSON(w, http.StatusCreated, resp)
}

func (h *Handler) GetNotificationStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		utils.WriteError(w, http.StatusBadRequest, "id is required")
		return
	}

	resp, err := h.service.GetNotificationStatus(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrNotificationNotFound):
			utils.WriteError(w, http.StatusNotFound, "notification not found")
		default:
			slog.Warn("Failed to get notification status", "id", id, "error", err)
			utils.WriteError(w, http.StatusInternalServerError, "failed to get notification status")
		}
		return
	}

	utils.SendJSON(w, http.StatusOK, resp)
}

func (h *Handler) CancelNotification(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		utils.WriteError(w, http.StatusBadRequest, "id is required")
		return
	}

	err := h.service.CancelNotification(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrNotificationNotFound):
			utils.WriteError(w, http.StatusNotFound, "notification not found")
		case errors.Is(err, apperrors.ErrNotificationAlreadyCancelled):
			utils.WriteError(w, http.StatusConflict, "notification already cancelled")
		default:
			slog.Warn("Failed to cancel notification", "id", id, "error", err)
			utils.WriteError(w, http.StatusInternalServerError, "failed to cancel notification")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetAllNotifications(w http.ResponseWriter, r *http.Request) {
	slog.Info("GetAllNotifications called")

	notifications, err := h.service.GetAllNotifications(r.Context())
	if err != nil {
		slog.Warn("Failed to get all notifications", "error", err)
		utils.WriteError(w, http.StatusInternalServerError, "failed to get notifications")
		return
	}

	if notifications == nil {
		slog.Warn("GetAllNotifications returned nil")
		notifications = []*models.Notification{}
	}

	slog.Info("GetAllNotifications success", "count", len(notifications))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(notifications); err != nil {
		slog.Error("Failed to encode notifications", "error", err)
	}
}
