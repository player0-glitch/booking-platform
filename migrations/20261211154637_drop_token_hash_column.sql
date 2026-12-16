-- +goose Up
-- +goose StatementBegin
--- fail fast 
SET lock_timeout='2s';
ALTER TABLE app_sessions DROP COLUMN IF EXISTS token_hash;

CREATE UNIQUE INDEX uq_active_role_grant_scope ON
user_role_grants (user_id, role_id, organisation_id)
NULLS NOT DISTINCT
WHERE revoked_at IS NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE app_sessions ADD COLUMN IF NOT EXISTS
token_hash  BYTEA NOT NULL UNIQUE;

DROP INDEX uq_active_role_grant_scope;
-- +goose StatementEnd
