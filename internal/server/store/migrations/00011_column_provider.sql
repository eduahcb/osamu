-- +goose Up
-- A coluna escolhe o provedor (pelo nome que o dono do runner deu a ele); vazio deixa o runner decidir.
ALTER TABLE board_columns ADD COLUMN provider text NOT NULL DEFAULT '';

-- O runner anuncia todos os provedores: a lista com os modelos de cada um e qual é o padrão.
-- As colunas executor, models e error seguem com os valores do provedor padrão.
ALTER TABLE runner_models ADD COLUMN providers jsonb NOT NULL DEFAULT '[]';
ALTER TABLE runner_models ADD COLUMN default_provider text NOT NULL DEFAULT '';

-- O provedor que a execução de fato usou.
ALTER TABLE runs ADD COLUMN provider text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE runs DROP COLUMN provider;
ALTER TABLE runner_models DROP COLUMN default_provider;
ALTER TABLE runner_models DROP COLUMN providers;
ALTER TABLE board_columns DROP COLUMN provider;
