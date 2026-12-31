-- +goose Up
ALTER TABLE notifications
ADD COLUMN next_retry_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE notifications
DROP COLUMN next_retry_at;
