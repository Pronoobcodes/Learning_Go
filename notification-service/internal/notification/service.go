package notification

import (
	"context"
	"errors"

	"notification-service/internal/store"
	"notification-service/internal/store/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrInvalidRecipient = errors.New("recipient is required")
	ErrInvalidChannel   = errors.New("invalid notification channel")
	ErrInvalidBody      = errors.New("notification body is required")
	ErrInvalidStatus    = errors.New("invalid notification status")
)

type Service struct {
	store         *store.NotificationStore
	templateStore *store.TemplateStore
}

func NewService(notificationStore *store.NotificationStore, templateStore *store.TemplateStore) *Service {
	return &Service{
		store:         notificationStore,
		templateStore: templateStore,
	}
}


type CreateInput struct {
	Recipient   string
	Channel     string
	Subject     string
	Body        string
	ScheduledAt pgtype.Timestamptz
}

func (s *Service) Create(
	ctx context.Context,
	input CreateInput,
) (db.Notification, error) {

	if input.Recipient == "" {
		return db.Notification{}, ErrInvalidRecipient
	}

	if !isValidChannel(input.Channel) {
		return db.Notification{}, ErrInvalidChannel
	}

	if input.Body == "" {
		return db.Notification{}, ErrInvalidBody
	}

	id := uuid.New()

	params := db.CreateNotificationParams{
		ID: pgtype.UUID{
			Bytes: id,
			Valid: true,
		},
		Recipient: input.Recipient,
		Channel:   input.Channel,
		Subject: pgtype.Text{
			String: input.Subject,
			Valid:  input.Subject != "",
		},
		Body:        input.Body,
		ScheduledAt: input.ScheduledAt,
	}

	return s.store.Create(ctx, params)
}

func (s *Service) GetByID(
	ctx context.Context,
	id pgtype.UUID,
) (db.Notification, error) {
	return s.store.GetByID(ctx, id)
}

func (s *Service) List(
	ctx context.Context,
	limit int32,
	offset int32,
) ([]db.Notification, error) {

	if limit <= 0 {
		limit = 20
	}

	if limit > 100 {
		limit = 100
	}

	if offset < 0 {
		offset = 0
	}

	return s.store.List(ctx, limit, offset)
}

func (s *Service) UpdateStatus(
	ctx context.Context,
	id pgtype.UUID,
	status string,
) (db.Notification, error) {

	switch status {
	case "pending", "processing", "sent", "failed":
	default:
		return db.Notification{}, ErrInvalidStatus
	}

	return s.store.UpdateStatus(ctx, id, status)
}

func (s *Service) IncrementAttempts(
	ctx context.Context,
	id pgtype.UUID,
) (db.Notification, error) {
	return s.store.IncrementAttempts(ctx, id)
}

func (s *Service) RecordError(
	ctx context.Context,
	id pgtype.UUID,
	message string,
) error {
	return s.store.UpdateError(ctx, id, message)
}

func (s *Service) GetPending(
	ctx context.Context,
	limit int32,
) ([]db.Notification, error) {
	if limit <= 0 {
		limit = 20
	}

	return s.store.GetPending(ctx, limit)
}

func (s *Service) ScheduleRetry(
	ctx context.Context,
	id pgtype.UUID,
	nextRetryAt pgtype.Timestamptz,
) (db.Notification, error) {
	return s.store.ScheduleRetry(ctx, id, nextRetryAt)
}

func (s *Service) RecoverStuck(
	ctx context.Context,
) ([]db.Notification, error) {
	return s.store.RecoverStuck(ctx)
}

func isValidChannel(channel string) bool {
	switch channel {
	case "email", "sms", "push":
		return true
	default:
		return false
	}
}

func (s *Service) SaveTemplate(
	ctx context.Context,
	t Template,
) error {
	return s.templateStore.Create(
		ctx,
		t.Name,
		t.Subject,
		t.Body,
	)
}

func (s *Service) RenderNotification(
	ctx context.Context,
	name string,
	data map[string]string,
) (string, string, error) {

	tmpl, err := s.templateStore.GetByName(ctx, name)
	if err != nil {
		return "", "", err
	}

	appTemplate := Template{
		Name:    tmpl.Name,
		Subject: tmpl.Subject,
		Body:    tmpl.Body,
	}

	return RenderTemplate(appTemplate, data)
}