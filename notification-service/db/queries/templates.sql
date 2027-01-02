-- name: CreateTemplate :exec
INSERT INTO templates (
    id,
    name,
    subject,
    body
)
VALUES ($1, $2, $3, $4)
ON CONFLICT (name)
DO UPDATE SET
    subject = EXCLUDED.subject,
    body = EXCLUDED.body,
    updated_at = NOW();


-- name: GetTemplateByName :one
SELECT
    id,
    name,
    subject,
    body,
    created_at,
    updated_at
FROM templates
WHERE name = $1
LIMIT 1;


-- name: ListTemplates :many
SELECT
    id,
    name,
    subject,
    body,
    created_at,
    updated_at
FROM templates
ORDER BY created_at DESC;