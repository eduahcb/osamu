-- +goose Up
CREATE TABLE boards (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Projetos são cadastrados à parte: um quadro reúne cards de vários deles.
-- O projeto é o repositório, identificado pela URL do origin já normalizada
-- (ver internal/gitorigin). A pasta no disco é problema de cada runner.
CREATE TABLE projects (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text        NOT NULL,
    origin     text        NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE board_columns (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    board_id   bigint      NOT NULL REFERENCES boards (id) ON DELETE CASCADE,
    name       text        NOT NULL,
    position   integer     NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    -- permite que cards referenciem a coluna junto com o quadro
    UNIQUE (id, board_id)
);

CREATE TABLE cards (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    board_id      bigint      NOT NULL REFERENCES boards (id) ON DELETE CASCADE,
    column_id     bigint      NOT NULL,
    -- cada card trabalha em exatamente um projeto
    project_id bigint      NOT NULL REFERENCES projects (id),
    title         text        NOT NULL,
    description   text        NOT NULL DEFAULT '',
    position      integer     NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    -- o banco garante que o card nunca vá para a coluna de outro quadro
    FOREIGN KEY (column_id, board_id) REFERENCES board_columns (id, board_id)
);

CREATE INDEX board_columns_board_idx ON board_columns (board_id, position);
CREATE INDEX cards_column_idx ON cards (column_id, position);
CREATE INDEX cards_board_idx ON cards (board_id);
CREATE INDEX cards_project_idx ON cards (project_id);

-- +goose Down
DROP TABLE cards;
DROP TABLE board_columns;
DROP TABLE projects;
DROP TABLE boards;
