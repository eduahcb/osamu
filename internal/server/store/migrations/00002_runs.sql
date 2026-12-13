-- +goose Up
-- Por enquanto o agente é configurado na própria coluna. Sem instruções, não há agente.
ALTER TABLE board_columns
    ADD COLUMN instructions text   NOT NULL DEFAULT '',
    ADD COLUMN model        text   NOT NULL DEFAULT '',
    ADD COLUMN tools        text[] NOT NULL DEFAULT '{read,edit}';

-- Uma execução de um agente sobre um card. Esta tabela também é a fila.
CREATE TABLE runs (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    card_id     bigint      NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    column_id   bigint      REFERENCES board_columns (id) ON DELETE SET NULL,
    status      text        NOT NULL DEFAULT 'queued'
                CHECK (status IN ('queued', 'running', 'succeeded', 'failed', 'canceled')),
    error       text        NOT NULL DEFAULT '',
    result      text        NOT NULL DEFAULT '',
    commit_hash text        NOT NULL DEFAULT '',
    turns       integer     NOT NULL DEFAULT 0,
    tokens      integer     NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT now(),
    started_at  timestamptz,
    finished_at timestamptz
);

-- O banco garante no máximo uma execução ativa por card.
CREATE UNIQUE INDEX runs_one_active_per_card ON runs (card_id)
    WHERE status IN ('queued', 'running');
CREATE INDEX runs_queue_idx ON runs (id) WHERE status = 'queued';

CREATE TABLE run_events (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    run_id     bigint      NOT NULL REFERENCES runs (id) ON DELETE CASCADE,
    data       jsonb       NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX run_events_run_idx ON run_events (run_id, id);

-- +goose Down
DROP TABLE run_events;
DROP TABLE runs;
ALTER TABLE board_columns DROP COLUMN instructions, DROP COLUMN model, DROP COLUMN tools;
