-- name: CreateProject :one
INSERT INTO projects (name, repo_path) VALUES ($1, $2) RETURNING *;

-- name: ListProjects :many
SELECT * FROM projects ORDER BY id;

-- name: GetProject :one
SELECT * FROM projects WHERE id = $1;

-- name: LockProject :one
-- Trava o projeto até o fim da transação: dois movimentos no mesmo board não se atropelam.
SELECT id FROM projects WHERE id = $1 FOR UPDATE;

-- name: CreateColumn :one
INSERT INTO board_columns (project_id, name, position)
VALUES (
    @project_id, @name,
    (SELECT COALESCE(MAX(position) + 1, 0) FROM board_columns WHERE project_id = @project_id)
)
RETURNING *;

-- name: GetColumn :one
SELECT * FROM board_columns WHERE id = $1;

-- name: ListColumns :many
SELECT * FROM board_columns WHERE project_id = $1 ORDER BY position, id;

-- name: RenameColumn :one
UPDATE board_columns SET name = $2 WHERE id = $1 RETURNING *;

-- name: SetColumnPosition :exec
UPDATE board_columns SET position = $2 WHERE id = $1;

-- name: DeleteColumn :execrows
DELETE FROM board_columns WHERE id = $1;

-- name: CountCardsInColumn :one
SELECT count(*) FROM cards WHERE column_id = $1;

-- name: CreateCard :one
INSERT INTO cards (project_id, column_id, title, description, position)
VALUES (
    @project_id, @column_id, @title, @description,
    (SELECT COALESCE(MAX(position) + 1, 0) FROM cards WHERE column_id = @column_id)
)
RETURNING *;

-- name: GetCard :one
SELECT * FROM cards WHERE id = $1;

-- name: ListCards :many
SELECT * FROM cards WHERE project_id = $1 ORDER BY column_id, position, id;

-- name: ListCardIDs :many
SELECT id FROM cards WHERE column_id = $1 ORDER BY position, id;

-- name: UpdateCard :one
UPDATE cards SET title = $2, description = $3, updated_at = now() WHERE id = $1 RETURNING *;

-- name: SetCardColumn :exec
UPDATE cards SET column_id = $2, updated_at = now() WHERE id = $1;

-- name: SetCardPosition :exec
UPDATE cards SET position = $2 WHERE id = $1;

-- name: DeleteCard :execrows
DELETE FROM cards WHERE id = $1;
