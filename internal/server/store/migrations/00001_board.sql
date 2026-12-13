-- +goose Up
CREATE TABLE projects (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text        NOT NULL,
    repo_path  text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE board_columns (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id bigint      NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    name       text        NOT NULL,
    position   integer     NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    -- permite que cards referenciem a coluna junto com o projeto
    UNIQUE (id, project_id)
);

CREATE TABLE cards (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id  bigint      NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    column_id   bigint      NOT NULL,
    title       text        NOT NULL,
    description text        NOT NULL DEFAULT '',
    position    integer     NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    -- o banco garante que o card nunca vá para a coluna de outro projeto
    FOREIGN KEY (column_id, project_id) REFERENCES board_columns (id, project_id)
);

CREATE INDEX board_columns_project_idx ON board_columns (project_id, position);
CREATE INDEX cards_column_idx ON cards (column_id, position);
CREATE INDEX cards_project_idx ON cards (project_id);

-- +goose Down
DROP TABLE cards;
DROP TABLE board_columns;
DROP TABLE projects;
