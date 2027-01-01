package store

import (
	"context"

	"notification-service/internal/store/db"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationStore struct {
	queries *db.Queries
}

func NewNotificationStore(pool *pgxpool.Pool) *NotificationStore {
	return &NotificationStore{
		queries: db.New(pool),
	}
}

// Create a notification
func (s *NotificationStore) Create(
	ctx context.Context,
	params db.CreateNotificationParams,
) (db.Notification, error) {
	return s.queries.CreateNotification(ctx, params)
}

// Retrieve a notification by ID
func (s *NotificationStore) GetByID(
	ctx context.Context,
	id pgtype.UUID,
) (db.Notification, error) {
	return s.queries.GetNotification(ctx, id)
}

// List notifications with pagination
func (s *NotificationStore) List(
	ctx context.Context,
	limit int32,
	offset int32,
) ([]db.Notification, error) {
	return s.queries.ListNotifications(ctx, db.ListNotificationsParams{
		Limit:  limit,
		Offset: offset,
	})
}

// Retrieve pending notifications
func (s *NotificationStore) GetPending(
	ctx context.Context,
	limit int32,
) ([]db.Notification, error) {
	return s.queries.GetPendingNotifications(ctx, limit)
}

// Update notification status
func (s *NotificationStore) UpdateStatus(
	ctx context.Context,
	id pgtype.UUID,
	status string,
) (db.Notification, error) {
	return s.queries.UpdateNotificationStatus(
		ctx,
		db.UpdateNotificationStatusParams{
			ID:     id,
			Status: status,
		},
	)
}

// Increment delivery attempts
func (s *NotificationStore) IncrementAttempts(
	ctx context.Context,
	id pgtype.UUID,
) (db.Notification, error) {
	return s.queries.IncrementNotificationAttempts(ctx, id)
}

// Record a delivery error
func (s *NotificationStore) UpdateError(
	ctx context.Context,
	id pgtype.UUID,
	message string,
) error {
	return s.queries.UpdateNotificationError(
		ctx,
		db.UpdateNotificationErrorParams{
			ID: id,
			LastError: pgtype.Text{
				String: message,
				Valid:  true,
			},
		},
	)
}

func (s *NotificationStore) ScheduleRetry(
	ctx context.Context,
	id pgtype.UUID,
	nextRetryAt pgtype.Timestamptz,
) (db.Notification, error) {
	return s.queries.ScheduleNotificationRetry(
		ctx,
		db.ScheduleNotificationRetryParams{
			ID:          id,
			NextRetryAt: nextRetryAt,
		},
	)
}

func (s *NotificationStore) RecoverStuck(
	ctx context.Context,
) ([]db.Notification, error) {
	return s.queries.RecoverStuckNotifications(ctx)
}
