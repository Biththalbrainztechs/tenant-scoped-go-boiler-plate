-- +goose Up
-- +goose StatementBegin
CREATE TABLE "role" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "role_type"  varchar NOT NULL UNIQUE,
    "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMP NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "role";
-- +goose StatementEnd
