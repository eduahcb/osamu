-- name: CreatePublishRun :one
INSERT INTO runs (card_id, kind) VALUES ($1, 'publish') RETURNING *;

-- name: HasCommit :one
SELECT EXISTS (SELECT 1 FROM runs WHERE card_id = $1 AND commit_hash <> '');

-- name: HasPendingReview :one
SELECT EXISTS (SELECT 1 FROM runs WHERE card_id = $1 AND review = 'pending');

-- name: GetPublishJob :one
SELECT r.id AS run_id, c.id AS card_id, c.title, c.description, p.path AS repo_path
FROM runs r
JOIN cards c ON c.id = r.card_id
JOIN repositories p ON p.id = c.repository_id
WHERE r.id = $1;

-- name: SetCardPR :exec
UPDATE cards SET pr_url = $2, updated_at = now() WHERE id = $1;
