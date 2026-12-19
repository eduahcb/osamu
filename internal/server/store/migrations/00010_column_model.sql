-- +goose Up
-- O modelo passa do agente para a coluna: o mesmo agente roda em vários boards, e cada coluna
-- pode usar um modelo diferente. Vazio usa o padrão do runner.
ALTER TABLE board_columns ADD COLUMN model text NOT NULL DEFAULT '';

-- Nada muda de comportamento: cada coluna herda o modelo da última versão do agente que ela usa.
UPDATE board_columns c SET model = v.model
FROM (SELECT DISTINCT ON (agent_id) agent_id, model FROM agent_versions ORDER BY agent_id, version DESC) v
WHERE v.agent_id = c.agent_id;

ALTER TABLE agent_versions DROP COLUMN model;

-- Os modelos que o provedor do runner oferece, na última vez que ele os anunciou. Há um runner
-- por vez, então é uma linha só; a restrição em id impede uma segunda.
CREATE TABLE runner_models (
    id         boolean     PRIMARY KEY DEFAULT true CHECK (id),
    executor   text        NOT NULL DEFAULT '',
    models     text[]      NOT NULL DEFAULT '{}',
    error      text        NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE runner_models;

ALTER TABLE agent_versions ADD COLUMN model text NOT NULL DEFAULT '';

-- O agente volta com o modelo de uma das colunas que o usam, a de menor id.
UPDATE agent_versions v SET model = c.model
FROM (SELECT DISTINCT ON (agent_id) agent_id, model FROM board_columns WHERE agent_id IS NOT NULL ORDER BY agent_id, id) c
WHERE c.agent_id = v.agent_id;

ALTER TABLE board_columns DROP COLUMN model;
