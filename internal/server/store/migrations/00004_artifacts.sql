-- +goose Up
ALTER TABLE board_columns
    ADD COLUMN produces text NOT NULL DEFAULT '', -- título do documento, ex.: Plano
    ADD COLUMN advance  text NOT NULL DEFAULT 'manual' CHECK (advance IN ('manual', 'approval', 'auto'));

ALTER TABLE runs
    ADD COLUMN review   text NOT NULL DEFAULT '' CHECK (review IN ('', 'pending', 'approved', 'rejected')),
    ADD COLUMN feedback text NOT NULL DEFAULT ''; -- o que você pediu para mudar

-- Documentos de um card. Cada gravação é uma versão nova.
CREATE TABLE artifacts (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    card_id    bigint      NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    run_id     bigint      REFERENCES runs (id) ON DELETE SET NULL, -- vazio: editado por você
    name       text        NOT NULL,
    version    integer     NOT NULL,
    content    text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (card_id, name, version)
);

-- +goose Down
DROP TABLE artifacts;
ALTER TABLE runs DROP COLUMN review, DROP COLUMN feedback;
ALTER TABLE board_columns DROP COLUMN produces, DROP COLUMN advance;
