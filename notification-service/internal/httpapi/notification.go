package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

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
	Recipient   string     `json:"recipient"`
	Channel     string     `json:"channel"`
	Subject     string     `json:"subject"`
	Body        string     `json:"body"`
	ScheduledAt *time.Time `json:"scheduled_at"`
}

type CreateTemplateRequest struct {
	Name    string `json:"name"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type RenderTemplateRequest struct {
    Data map[string]string `json:"data"`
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

	input := notification.CreateInput{
		Recipient: req.Recipient,
		Channel:   req.Channel,
		Subject:   req.Subject,
		Body:      req.Body,
	}

	if req.ScheduledAt != nil {
		input.ScheduledAt.Time = *req.ScheduledAt
		input.ScheduledAt.Valid = true
	}

	result, err := h.service.Create(r.Context(), input)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(result)
}

func (h *NotificationHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	var id pgtype.UUID

	if err := id.Scan(r.PathValue("id")); err != nil {
		http.Error(w, "Invalid notification ID", http.StatusBadRequest)
		return
	}

	result, err := h.service.GetByID(r.Context(), id)

	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Notification not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *NotificationHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	limit := int32(20)
	offset := int32(0)

	if value := r.URL.Query().Get("limit"); value != "" {
		n, err := strconv.ParseInt(value, 10, 32)
		if err != nil || n <= 0 {
			http.Error(w, "Invalid limit", http.StatusBadRequest)
			return
		}
		limit = int32(n)
	}

	if value := r.URL.Query().Get("offset"); value != "" {
		n, err := strconv.ParseInt(value, 10, 32)
		if err != nil || n < 0 {
			http.Error(w, "Invalid offset", http.StatusBadRequest)
			return
		}
		offset = int32(n)
	}

	result, err := h.service.List(r.Context(), limit, offset)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *NotificationHandler) CreateTemplate(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req CreateTemplateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	tmpl := notification.Template{
		Name:    req.Name,
		Subject: req.Subject,
		Body:    req.Body,
	}

	if err := h.service.SaveTemplate(r.Context(), tmpl); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Template created successfully",
		"name":    tmpl.Name,
	})
}

func (h *NotificationHandler) RenderTemplate(
    w http.ResponseWriter,
    r *http.Request,
) {
    var req RenderTemplateRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

	subject, body, err := h.service.RenderNotification(
		r.Context(),
		r.PathValue("name"),
		req.Data,
	)

    if errors.Is(err, notification.ErrTemplateNotFound) {
        http.Error(w, "Template not found", http.StatusNotFound)
        return
    }

    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    w.Header().Set("Content-Type", "application/json")

    json.NewEncoder(w).Encode(map[string]string{
        "subject": subject,
        "body":    body,
    })
}