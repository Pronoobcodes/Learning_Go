package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"notification-service/internal/store/db"
)

type TemplateStore struct {
	queries *db.Queries
}

func NewTemplateStore(pool db.DBTX) *TemplateStore {
	return &TemplateStore{
		queries: db.New(pool),
	}
}

func (s *TemplateStore) Create(
	ctx context.Context,
	name string,
	subject string,
	body string,
) error {
	id := uuid.New()

	return s.queries.CreateTemplate(ctx, db.CreateTemplateParams{
		ID:      uuidToPgUUID(id),
		Name:    name,
		Subject: subject,
		Body:    body,
	})
}

func (s *TemplateStore) GetByName(
	ctx context.Context,
	name string,
) (db.Template, error) {
	return s.queries.GetTemplateByName(ctx, name)
}

func (s *TemplateStore) List(
	ctx context.Context,
) ([]db.Template, error) {
	return s.queries.ListTemplates(ctx)
}

func uuidToPgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{
		Bytes: id,
		Valid: true,
	}
}
