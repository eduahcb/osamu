-- name: CreateBoard :one
INSERT INTO boards (name) VALUES ($1) RETURNING *;

-- name: ListBoards :many
-- "search" já chega com os curingas escapados.
SELECT * FROM boards
WHERE name ILIKE '%' || sqlc.arg(search)::text || '%'
ORDER BY id DESC
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(skip);

-- name: CountBoards :one
SELECT count(*) FROM boards WHERE name ILIKE '%' || sqlc.arg(search)::text || '%';

-- name: GetBoard :one
SELECT * FROM boards WHERE id = $1;

-- name: LockBoard :one
-- Trava o quadro até o fim da transação: dois movimentos nele não se atropelam.
SELECT id FROM boards WHERE id = $1 FOR UPDATE;

-- name: CreateRepository :one
INSERT INTO repositories (name, path) VALUES ($1, $2) RETURNING *;

-- name: ListRepositories :many
SELECT * FROM repositories ORDER BY name, id;

-- name: SearchRepositories :many
-- Pelo nome ou pela pasta; "search" já chega com os curingas escapados.
SELECT * FROM repositories
WHERE name ILIKE '%' || sqlc.arg(search)::text || '%' OR path ILIKE '%' || sqlc.arg(search)::text || '%'
ORDER BY name, id
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(skip);

-- name: CountRepositories :one
SELECT count(*) FROM repositories
WHERE name ILIKE '%' || sqlc.arg(search)::text || '%' OR path ILIKE '%' || sqlc.arg(search)::text || '%';

-- name: DeleteRepository :execrows
DELETE FROM repositories WHERE id = $1;

-- name: CreateColumn :one
INSERT INTO board_columns (board_id, name, position)
VALUES (
    @board_id, @name,
    (SELECT COALESCE(MAX(position) + 1, 0) FROM board_columns WHERE board_id = @board_id)
)
RETURNING *;

-- name: GetColumn :one
SELECT * FROM board_columns WHERE id = $1;

-- name: ListColumns :many
SELECT * FROM board_columns WHERE board_id = $1 ORDER BY position, id;

-- name: RenameColumn :one
UPDATE board_columns SET name = $2 WHERE id = $1 RETURNING *;

-- name: SetColumnPosition :exec
UPDATE board_columns SET position = $2 WHERE id = $1;

-- name: DeleteColumn :execrows
DELETE FROM board_columns WHERE id = $1;

-- name: CountCardsInColumn :one
SELECT count(*) FROM cards WHERE column_id = $1;

-- name: CreateCard :one
INSERT INTO cards (board_id, column_id, repository_id, title, description, position)
VALUES (
    @board_id, @column_id, @repository_id, @title, @description,
    (SELECT COALESCE(MAX(position) + 1, 0) FROM cards WHERE column_id = @column_id)
)
RETURNING *;

-- name: GetCard :one
SELECT * FROM cards WHERE id = $1;

-- name: ListCards :many
SELECT * FROM cards WHERE board_id = $1 ORDER BY column_id, position, id;

-- name: ListCardIDs :many
SELECT id FROM cards WHERE column_id = $1 ORDER BY position, id;

-- name: UpdateCard :one
UPDATE cards SET title = $2, description = $3, repository_id = $4, updated_at = now()
WHERE id = $1 RETURNING *;

-- name: SetCardColumn :exec
UPDATE cards SET column_id = $2, updated_at = now() WHERE id = $1;

-- name: SetCardPosition :exec
UPDATE cards SET position = $2 WHERE id = $1;

-- name: DeleteCard :execrows
DELETE FROM cards WHERE id = $1;
