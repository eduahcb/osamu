-- name: CreateArtifact :one
INSERT INTO artifacts (card_id, run_id, name, version, content)
VALUES (
    @card_id, @run_id, @name,
    (SELECT COALESCE(MAX(version), 0) + 1 FROM artifacts WHERE card_id = @card_id AND name = @name),
    @content
)
RETURNING *;

-- name: ListLatestArtifacts :many
SELECT DISTINCT ON (name) * FROM artifacts WHERE card_id = $1 ORDER BY name, version DESC;

-- name: ArtifactExists :one
SELECT EXISTS (SELECT 1 FROM artifacts WHERE card_id = $1 AND name = $2);

-- name: GetRun :one
SELECT * FROM runs WHERE id = $1;

-- name: SetRunReview :exec
UPDATE runs SET review = $2 WHERE id = $1;

-- name: ClearPendingReview :exec
-- Mover o card à mão encerra a espera por aprovação.
UPDATE runs SET review = '' WHERE card_id = $1 AND review = 'pending';
