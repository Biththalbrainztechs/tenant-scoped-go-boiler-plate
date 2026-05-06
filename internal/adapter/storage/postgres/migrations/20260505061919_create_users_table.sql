-- +goose Up
-- +goose StatementBegin
CREATE TABLE users (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    phone          TEXT        UNIQUE,
    email          TEXT        UNIQUE,
    full_name      TEXT,
    user_type      TEXT        NOT NULL CHECK (user_type IN ('customer', 'tenant_admin', 'platform_admin')),
    password_hash  TEXT,
    username       VARCHAR,
    tenant_id      UUID,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ,
    last_login_at  TIMESTAMPTZ,
    is_password_expired BOOLEAN 
);
CREATE TABLE tenant_admins (
    user_id    UUID      PRIMARY KEY REFERENCES users(id),
    is_owner   BOOLEAN   NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
CREATE INDEX tenant_admins_user_id_idx ON tenant_admins(user_id);
 
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tenant_admins;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
