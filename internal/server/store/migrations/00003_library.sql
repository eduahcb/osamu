-- +goose Up
-- O nome fica no item; o conteúdo fica nas versões, que nunca são alteradas.
CREATE TABLE skills (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text        NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- As references pertencem à skill e são versionadas junto com ela.
CREATE TABLE skill_versions (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    skill_id    bigint      NOT NULL REFERENCES skills (id) ON DELETE CASCADE,
    version     integer     NOT NULL,
    description text        NOT NULL,
    body        text        NOT NULL,
    refs        jsonb       NOT NULL DEFAULT '[]',
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (skill_id, version)
);

CREATE TABLE agents (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text        NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- skill_ids guarda a ordem. Cada execução usa a última versão de cada skill.
CREATE TABLE agent_versions (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    agent_id     bigint      NOT NULL REFERENCES agents (id) ON DELETE CASCADE,
    version      integer     NOT NULL,
    instructions text        NOT NULL,
    model        text        NOT NULL,
    tools        text[]      NOT NULL,
    skill_ids    bigint[]    NOT NULL DEFAULT '{}',
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (agent_id, version)
);

ALTER TABLE board_columns ADD COLUMN agent_id bigint REFERENCES agents (id) ON DELETE RESTRICT;
-- O que cada execução usou: nomes e versões.
ALTER TABLE runs ADD COLUMN context jsonb NOT NULL DEFAULT '{}';

-- O agente que estava configurado dentro da coluna vira um item da biblioteca.
ALTER TABLE agents ADD COLUMN from_column bigint;

INSERT INTO agents (name, from_column)
SELECT CASE WHEN count(*) OVER (PARTITION BY name) > 1 THEN name || ' (' || id || ')' ELSE name END, id
FROM board_columns WHERE instructions <> '';

INSERT INTO agent_versions (agent_id, version, instructions, model, tools)
SELECT a.id, 1, c.instructions, c.model, c.tools
FROM agents a JOIN board_columns c ON c.id = a.from_column;

UPDATE board_columns c SET agent_id = a.id FROM agents a WHERE a.from_column = c.id;

ALTER TABLE agents DROP COLUMN from_column;
ALTER TABLE board_columns DROP COLUMN instructions, DROP COLUMN model, DROP COLUMN tools;

-- +goose Down
ALTER TABLE board_columns
    ADD COLUMN instructions text   NOT NULL DEFAULT '',
    ADD COLUMN model        text   NOT NULL DEFAULT '',
    ADD COLUMN tools        text[] NOT NULL DEFAULT '{read,edit}';

UPDATE board_columns c SET instructions = v.instructions, model = v.model, tools = v.tools
FROM (SELECT DISTINCT ON (agent_id) * FROM agent_versions ORDER BY agent_id, version DESC) v
WHERE v.agent_id = c.agent_id;

ALTER TABLE runs DROP COLUMN context;
ALTER TABLE board_columns DROP COLUMN agent_id;
DROP TABLE agent_versions;
DROP TABLE agents;
DROP TABLE skill_versions;
DROP TABLE skills;
