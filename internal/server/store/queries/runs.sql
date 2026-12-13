-- name: SetColumnAgent :one
UPDATE board_columns SET agent_id = $2, produces = $3, advance = $4 WHERE id = $1 RETURNING *;

-- name: CreateRun :one
INSERT INTO runs (card_id, column_id, feedback) VALUES (@card_id, @column_id::bigint, @feedback) RETURNING *;

-- name: HasActiveRun :one
SELECT EXISTS (SELECT 1 FROM runs WHERE card_id = $1 AND status IN ('queued', 'running'));

-- name: ClaimRun :one
-- Pega o próximo da fila. SKIP LOCKED faz dois consumidores nunca pegarem o mesmo.
UPDATE runs SET status = 'running', started_at = now()
WHERE id = (
    SELECT id FROM runs WHERE status = 'queued' ORDER BY id FOR UPDATE SKIP LOCKED LIMIT 1
)
RETURNING id, kind;

-- name: GetJob :one
-- Não devolve linha se a coluna deixou de ter agente depois de o card entrar na fila.
SELECT r.id AS run_id, c.id AS card_id, c.title, c.description,
       p.path AS repo_path, col.agent_id::bigint AS agent_id, col.produces, r.feedback
FROM runs r
JOIN cards c ON c.id = r.card_id
JOIN repositories p ON p.id = c.repository_id
JOIN board_columns col ON col.id = r.column_id
WHERE r.id = $1 AND col.agent_id IS NOT NULL;

-- name: SetRunContext :exec
UPDATE runs SET context = $2 WHERE id = $1;

-- name: FinishRun :execrows
UPDATE runs
SET status = $2, error = $3, result = $4, commit_hash = $5, turns = $6, finished_at = now()
WHERE id = $1 AND status = 'running';

-- name: CancelQueuedRun :execrows
UPDATE runs SET status = 'canceled', finished_at = now() WHERE id = $1 AND status = 'queued';

-- name: FailRunningRuns :execrows
-- Na partida, o que ficou "rodando" foi interrompido junto com o server.
UPDATE runs SET status = 'failed', error = $1, finished_at = now() WHERE status = 'running';

-- name: ListCardRuns :many
SELECT * FROM runs WHERE card_id = $1 ORDER BY id DESC;

-- name: CreateRunEvent :exec
INSERT INTO run_events (run_id, data) VALUES ($1, $2);

-- name: ListRunEvents :many
SELECT * FROM run_events WHERE run_id = $1 ORDER BY id;

-- name: ListRunEventsAfter :many
SELECT * FROM run_events WHERE run_id = $1 AND id > $2 ORDER BY id;

-- name: ListLatestRuns :many
-- A execução mais recente de cada card do quadro.
SELECT DISTINCT ON (r.card_id) r.*
FROM runs r
JOIN cards c ON c.id = r.card_id
WHERE c.board_id = $1
ORDER BY r.card_id, r.id DESC;

-- name: GetRunStatus :one
SELECT status FROM runs WHERE id = $1;

-- name: AddRunUsage :exec
UPDATE runs
SET input_tokens = input_tokens + $2,
    output_tokens = output_tokens + $3,
    tokens = tokens + $2 + $3
WHERE id = $1;

-- name: ListBoardUsage :many
-- Total por card do quadro, somando todas as runs.
SELECT r.card_id, SUM(r.tokens)::bigint AS tokens
FROM runs r
JOIN cards c ON c.id = r.card_id
WHERE c.board_id = $1
GROUP BY r.card_id
HAVING SUM(r.tokens) > 0;
