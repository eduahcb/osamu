-- +goose Up
-- Chave de API pessoal, para a CLI e o runner. Só o hash fica aqui: a chave
-- inteira aparece uma vez, na criação. last4 ajuda a reconhecê-la na lista.
CREATE TABLE api_keys (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name         text        NOT NULL,
    key_hash     bytea       NOT NULL UNIQUE,
    last4        text        NOT NULL,
    expires_at   timestamptz,
    revoked_at   timestamptz,
    last_used_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX api_keys_user_idx ON api_keys (user_id);

-- +goose Down
DROP TABLE api_keys;
