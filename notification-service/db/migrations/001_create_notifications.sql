
-- +goose Up

CREATE TABLE notifications (
    id UUID PRIMARY KEY,
    recipient VARCHAR(255) NOT NULL,
    channel VARCHAR(20) NOT NULL,
    subject VARCHAR(255),
    body TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    scheduled_at TIMESTAMPTZ,
    sent_at TIMESTAMPTZ,
    attempts INTEGER NOT NULL DEFAULT 0,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT valid_channel
        CHECK (channel IN ('email', 'sms', 'push')),

    CONSTRAINT valid_status
        CHECK (status IN ('pending', 'processing', 'sent', 'failed'))
);

CREATE INDEX idx_notifications_status
ON notifications(status);

CREATE INDEX idx_notifications_scheduled_at
ON notifications(scheduled_at);

-- +goose Down

DROP TABLE notifications;
