-- +goose Up
-- +goose StatementBegin
ALTER TABLE tenants
ADD CONSTRAINT fk_tenants_created_by
FOREIGN KEY (created_by)
REFERENCES users(id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tenants
DROP CONSTRAINT fk_tenants_created_by;
-- +goose StatementEnd
