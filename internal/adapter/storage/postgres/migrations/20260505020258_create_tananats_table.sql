-- +goose Up
-- +goose StatementBegin
   CREATE TABLE tenants (
    id                              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    legal_name                      TEXT        NOT NULL,
    trade_name                      TEXT,
    pan_number                      TEXT        UNIQUE,
    vat_number                      TEXT,
    registration_certificate_url    TEXT,
    onboarding_status               TEXT        NOT NULL DEFAULT 'pending',
    kyc_verified_at                 TIMESTAMPTZ,
    kyc_verified_by                 UUID,
    commission_rate                 NUMERIC(5,2) NOT NULL DEFAULT 8.00,
    payout_schedule                 TEXT        NOT NULL DEFAULT 'weekly',
    contact_email                   TEXT        NOT NULL,
    contact_phone                   TEXT        NOT NULL,
    contact_person_name             TEXT,
    created_by                      UUID NOT NULL,
    created_at                      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at                      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_tenants_onboarding_status ON tenants(onboarding_status);
CREATE INDEX idx_tenants_pan_number        ON tenants(pan_number);



-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tenants;
-- +goose StatementEnd
