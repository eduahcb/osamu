-- +goose Up
-- Só para as pessoas acharem o agente: não vai para o modelo.
ALTER TABLE agent_versions ADD COLUMN description text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE agent_versions DROP COLUMN description;
