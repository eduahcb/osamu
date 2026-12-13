-- +goose Up
-- "tokens" continua sendo o total; execuções antigas só têm ele.
ALTER TABLE runs ADD COLUMN input_tokens integer NOT NULL DEFAULT 0;
ALTER TABLE runs ADD COLUMN output_tokens integer NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE runs DROP COLUMN input_tokens;
ALTER TABLE runs DROP COLUMN output_tokens;
