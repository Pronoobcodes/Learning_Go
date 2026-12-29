package httpapi

import (
	"encoding/json"
	"net/http"

	"notification-service/internal/notification"
)

type NotificationHandler struct {
	service *notification.Service
}

func NewNotificationHandler(
	service *notification.Service,
) *NotificationHandler {
	return &NotificationHandler{
		service: service,
	}
}

type CreateNotificationRequest struct {
	Recipient string `json:"recipient"`
	Channel   string `json:"channel"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
}

func (h *NotificationHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req CreateNotificationRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	result, err := h.service.Create(
		r.Context(),
		notification.CreateInput{
			Recipient: req.Recipient,
			Channel:   req.Channel,
			Subject:   req.Subject,
			Body:      req.Body,
		},
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(result)
}
