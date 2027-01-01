
-- name: CreateNotification :one
INSERT INTO notifications (
    id,
    recipient,
    channel,
    subject,
    body,
    status,
    scheduled_at
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    'pending',
    $6
)
RETURNING *;


-- name: GetNotification :one
SELECT *
FROM notifications
WHERE id = $1
LIMIT 1;


-- name: ListNotifications :many
SELECT *
FROM notifications
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;


-- name: GetPendingNotifications :many
SELECT *
FROM notifications
WHERE status = 'pending'
    AND (scheduled_at IS NULL OR scheduled_at <= NOW())
    AND (next_retry_at IS NULL OR next_retry_at <= NOW())
ORDER BY created_at ASC
LIMIT $1;


-- name: UpdateNotificationStatus :one
UPDATE notifications
SET
    status = sqlc.arg(status)::text,
    processing_started_at = CASE
        WHEN sqlc.arg(status)::text = 'processing' THEN NOW()
        ELSE NULL
    END,
    sent_at = CASE
        WHEN sqlc.arg(status)::text = 'sent' THEN NOW()
        ELSE sent_at
    END,
    updated_at = NOW()
WHERE id = sqlc.arg(id)
RETURNING *;


-- name: IncrementNotificationAttempts :one
UPDATE notifications
SET
    attempts = attempts + 1,
    updated_at = NOW()
WHERE id = $1
RETURNING *;


-- name: UpdateNotificationError :exec
UPDATE notifications
SET
    last_error = $2,
    updated_at = NOW()
WHERE id = $1;


-- name: ScheduleNotificationRetry :one
UPDATE notifications
SET
    status = 'pending',
    next_retry_at = sqlc.arg(next_retry_at)::timestamptz,
    updated_at = NOW()
WHERE id = sqlc.arg(id)
RETURNING *;


-- name: RecoverStuckNotifications :many
UPDATE notifications
SET
    status = CASE
        WHEN attempts >= 3 THEN 'failed'
        ELSE 'pending'
    END,
    processing_started_at = NULL,
    next_retry_at = NULL,
    updated_at = NOW()
WHERE status = 'processing'
    AND COALESCE(processing_started_at, updated_at)
        < NOW() - INTERVAL '5 minutes'
RETURNING *;