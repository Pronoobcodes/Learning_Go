-- +goose Up
ALTER TABLE notifications
ADD COLUMN processing_started_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE notifications
DROP COLUMN processing_started_at;