-- name: GetAccountUser :one
SELECT u.* FROM users u
JOIN accounts a ON a.user_id = u.id
WHERE a.provider_id = $1 AND a.account_id = $2;

-- name: UpsertUserByEmail :one
-- Quem já existe com este e-mail é reaproveitado, para uma segunda forma de
-- entrar (no futuro) cair no mesmo usuário.
INSERT INTO users (name, email, email_verified, image)
VALUES ($1, $2, $3, $4)
ON CONFLICT (email) DO UPDATE
SET name = EXCLUDED.name,
    email_verified = users.email_verified OR EXCLUDED.email_verified,
    image = EXCLUDED.image,
    updated_at = now()
RETURNING *;

-- name: UpdateUserProfile :one
UPDATE users SET name = $2, email = $3, email_verified = $4, image = $5, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: CreateAccount :exec
INSERT INTO accounts (user_id, provider_id, account_id) VALUES ($1, $2, $3)
ON CONFLICT (provider_id, account_id) DO NOTHING;

-- name: CreateSession :one
INSERT INTO sessions (user_id, token_hash, expires_at, ip_address, user_agent)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetSessionUser :one
-- Só devolve sessão que ainda não expirou.
SELECT s.id AS session_id, s.expires_at, s.updated_at AS session_updated_at, u.*
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: RenewSession :exec
UPDATE sessions SET expires_at = $2, updated_at = now() WHERE id = $1;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at <= now();
