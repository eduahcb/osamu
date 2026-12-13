-- +goose Up
-- "publish" é o trabalho de enviar a branch e abrir o PR. Usa a mesma fila.
ALTER TABLE runs ADD COLUMN kind text NOT NULL DEFAULT 'agent' CHECK (kind IN ('agent', 'publish'));
ALTER TABLE cards ADD COLUMN pr_url text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE cards DROP COLUMN pr_url;
ALTER TABLE runs DROP COLUMN kind;
