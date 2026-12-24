-- name: SetColumnAgent :one
-- model e provider nulos mantêm o que a coluna já tinha; sem agente, não fazem sentido e são limpos.
UPDATE board_columns
SET agent_id = @agent_id, produces = @produces, advance = @advance,
    model = CASE WHEN @agent_id::bigint IS NULL THEN '' ELSE COALESCE(sqlc.narg('model')::text, model) END,
    provider = CASE WHEN @agent_id::bigint IS NULL THEN '' ELSE COALESCE(sqlc.narg('provider')::text, provider) END
WHERE id = @id RETURNING *;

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
       p.origin, col.agent_id::bigint AS agent_id, col.provider, col.model, col.produces, r.feedback
FROM runs r
JOIN cards c ON c.id = r.card_id
JOIN projects p ON p.id = c.project_id
JOIN board_columns col ON col.id = r.column_id
WHERE r.id = $1 AND col.agent_id IS NOT NULL;

-- name: SetRunContext :exec
UPDATE runs SET context = $2 WHERE id = $1;

-- name: SetRunModel :exec
-- O modelo que o runner de fato usou: o da coluna ou, se vazio, o padrão dele.
UPDATE runs SET context = jsonb_set(context, '{model}', to_jsonb(@model::text)) WHERE id = @id;

-- name: SetRunProvider :exec
-- O provedor que o runner de fato usou: o da coluna ou o que ele escolheu.
UPDATE runs SET provider = @provider WHERE id = @id;

-- name: SaveRunnerModels :exec
INSERT INTO runner_models (id, executor, models, error, providers, default_provider, updated_at)
VALUES (true, @executor, @models, @error, @providers, @default_provider, now())
ON CONFLICT (id) DO UPDATE
SET executor = EXCLUDED.executor, models = EXCLUDED.models, error = EXCLUDED.error,
    providers = EXCLUDED.providers, default_provider = EXCLUDED.default_provider, updated_at = now();

-- name: GetRunnerModels :one
SELECT executor, models, error, providers, default_provider, updated_at FROM runner_models WHERE id;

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

-- name: GetLatestCardRun :one
SELECT * FROM runs WHERE card_id = $1 ORDER BY id DESC LIMIT 1;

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
