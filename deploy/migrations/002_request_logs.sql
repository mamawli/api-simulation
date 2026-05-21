BEGIN;

CREATE TABLE request_logs (
    id BIGSERIAL PRIMARY KEY,
    api_definition_id TEXT NOT NULL REFERENCES api_definitions (id) ON DELETE CASCADE,
    method TEXT NOT NULL,
    path TEXT NOT NULL,
    request_headers JSONB NOT NULL DEFAULT '{}'::jsonb,
    request_query JSONB NOT NULL DEFAULT '{}'::jsonb,
    request_body TEXT NOT NULL DEFAULT '',
    response_status_code INTEGER NOT NULL CHECK (response_status_code BETWEEN 100 AND 599),
    response_headers JSONB NOT NULL DEFAULT '{}'::jsonb,
    response_body TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_request_logs_api_definition_created_at
    ON request_logs (api_definition_id, created_at DESC);

CREATE INDEX idx_request_logs_created_at
    ON request_logs (created_at);

COMMIT;
