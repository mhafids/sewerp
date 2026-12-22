CREATE SCHEMA IF NOT EXISTS supporting;

CREATE TABLE supporting.idempotency_keys (
    idempotency_key UUID PRIMARY KEY,
    method VARCHAR(10) NOT NULL,
    path VARCHAR(255) NOT NULL,
    request_hash BYTEA NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('processing', 'completed')),
    response_status INT NULL,
    response_body JSONB NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_supporting_idemp_expires ON supporting.idempotency_keys(expires_at);
