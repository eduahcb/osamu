-- name: ListSkills :many
-- A última versão de cada skill.
SELECT DISTINCT ON (s.name) s.id, s.name, s.created_at, v.version, v.description, v.body, v.refs
FROM skills s JOIN skill_versions v ON v.skill_id = s.id
ORDER BY s.name, v.version DESC;

-- name: SearchSkills :many
-- A última versão de cada skill; "search" já chega com os curingas escapados.
SELECT s.id, s.name, s.created_at, v.version, v.description, v.body, v.refs
FROM skills s JOIN skill_versions v ON v.skill_id = s.id
    AND v.version = (SELECT MAX(version) FROM skill_versions WHERE skill_id = s.id)
WHERE s.name ILIKE '%' || sqlc.arg(search)::text || '%'
ORDER BY s.name
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(skip);

-- name: CountSkills :one
SELECT count(*) FROM skills WHERE name ILIKE '%' || sqlc.arg(search)::text || '%';

-- name: ListSkillsByID :many
SELECT DISTINCT ON (s.id) s.id, s.name, v.version, v.description, v.body, v.refs
FROM skills s JOIN skill_versions v ON v.skill_id = s.id
WHERE s.id = ANY (@ids::bigint[])
ORDER BY s.id, v.version DESC;

-- name: CreateSkill :one
INSERT INTO skills (name) VALUES ($1) RETURNING *;

-- name: RenameSkill :one
-- O UPDATE também trava a linha: duas gravações não geram a mesma versão.
UPDATE skills SET name = $2 WHERE id = $1 RETURNING *;

-- name: CreateSkillVersion :one
INSERT INTO skill_versions (skill_id, version, description, body, refs)
VALUES (
    @skill_id,
    (SELECT COALESCE(MAX(version), 0) + 1 FROM skill_versions WHERE skill_id = @skill_id),
    @description, @body, @refs
)
RETURNING *;

-- name: LockSkill :one
SELECT id FROM skills WHERE id = $1 FOR UPDATE;

-- name: LockSkills :many
-- Impede que uma skill seja apagada enquanto um agente está sendo gravado com ela.
SELECT id FROM skills WHERE id = ANY (@ids::bigint[]) FOR SHARE;

-- name: ListAgentsUsingSkill :many
SELECT latest.name FROM (
    SELECT DISTINCT ON (a.id) a.name, v.skill_ids
    FROM agents a JOIN agent_versions v ON v.agent_id = a.id
    ORDER BY a.id, v.version DESC
) latest
WHERE @skill_id::bigint = ANY (latest.skill_ids);

-- name: DeleteSkill :execrows
DELETE FROM skills WHERE id = $1;

-- name: ListAgents :many
SELECT DISTINCT ON (a.name) a.id, a.name, a.created_at, v.version, v.description, v.instructions, v.model, v.tools, v.skill_ids
FROM agents a JOIN agent_versions v ON v.agent_id = a.id
ORDER BY a.name, v.version DESC;

-- name: SearchAgents :many
-- A última versão de cada agente; "search" já chega com os curingas escapados.
SELECT a.id, a.name, a.created_at, v.version, v.description, v.instructions, v.model, v.tools, v.skill_ids
FROM agents a JOIN agent_versions v ON v.agent_id = a.id
    AND v.version = (SELECT MAX(version) FROM agent_versions WHERE agent_id = a.id)
WHERE a.name ILIKE '%' || sqlc.arg(search)::text || '%'
ORDER BY a.name
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(skip);

-- name: CountAgents :one
SELECT count(*) FROM agents WHERE name ILIKE '%' || sqlc.arg(search)::text || '%';

-- name: GetAgent :one
SELECT a.id, a.name, v.version, v.instructions, v.model, v.tools, v.skill_ids
FROM agents a JOIN agent_versions v ON v.agent_id = a.id
WHERE a.id = $1
ORDER BY v.version DESC LIMIT 1;

-- name: CreateAgent :one
INSERT INTO agents (name) VALUES ($1) RETURNING *;

-- name: RenameAgent :one
UPDATE agents SET name = $2 WHERE id = $1 RETURNING *;

-- name: CreateAgentVersion :one
INSERT INTO agent_versions (agent_id, version, description, instructions, model, tools, skill_ids)
VALUES (
    @agent_id,
    (SELECT COALESCE(MAX(version), 0) + 1 FROM agent_versions WHERE agent_id = @agent_id),
    @description, @instructions, @model, @tools, @skill_ids
)
RETURNING *;

-- name: DeleteAgent :execrows
DELETE FROM agents WHERE id = $1;
