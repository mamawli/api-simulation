BEGIN;

CREATE TABLE services (
    id TEXT PRIMARY KEY,
    protocol TEXT NOT NULL CHECK (protocol IN ('SOAP', 'Rest')),
    name TEXT NOT NULL,
    base_path TEXT NOT NULL
);

CREATE TABLE api_definitions (
    id TEXT PRIMARY KEY,
    service_id TEXT NOT NULL REFERENCES services (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    method TEXT,
    path TEXT,
    soap_action TEXT,
    operation_name TEXT,
    import_source TEXT NOT NULL CHECK (import_source IN ('OPEN_API', 'WSDL', 'MANUAL')),
    CHECK (
        (method IS NOT NULL AND path IS NOT NULL)
        OR
        (soap_action IS NOT NULL OR operation_name IS NOT NULL)
    )
);

CREATE TABLE api_schemas (
    id TEXT PRIMARY KEY,
    api_definition_id TEXT NOT NULL REFERENCES api_definitions (id) ON DELETE CASCADE,
    direction TEXT NOT NULL CHECK (direction IN ('REQUEST', 'RESPONSE')),
    payload_type TEXT NOT NULL CHECK (payload_type IN ('Json', 'xml')),
    raw_schema TEXT NOT NULL,
    UNIQUE (api_definition_id, direction)
);

CREATE TABLE response_templates (
    id TEXT PRIMARY KEY,
    api_definition_id TEXT NOT NULL REFERENCES api_definitions (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    status_code INTEGER NOT NULL CHECK (status_code BETWEEN 100 AND 599),
    headers JSONB NOT NULL DEFAULT '{}'::jsonb,
    body TEXT NOT NULL,
    content_type TEXT NOT NULL
);

CREATE TABLE rules (
    id TEXT PRIMARY KEY,
    api_definition_id TEXT NOT NULL REFERENCES api_definitions (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    priority INTEGER NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    match_type TEXT NOT NULL CHECK (match_type IN ('ALL', 'ANY')),
    response_id TEXT NOT NULL REFERENCES response_templates (id) ON DELETE RESTRICT
);

CREATE TABLE conditions (
    id TEXT PRIMARY KEY,
    rule_id TEXT NOT NULL REFERENCES rules (id) ON DELETE CASCADE,
    source TEXT NOT NULL CHECK (
        source IN (
            'HEADER',
            'QUERY',
            'PATH',
            'BODY_JSONPATH',
            'BODY_XPATH',
            'COOKIE',
            'CLIENT_IP'
        )
    ),
    operator TEXT NOT NULL CHECK (
        operator IN (
            'EQ',
            'NEQ',
            'CONTAINS',
            'REGEX',
            'GT',
            'LT',
            'EXISTS'
        )
    ),
    key TEXT NOT NULL,
    value TEXT,
    CHECK (
        operator = 'EXISTS'
        OR value IS NOT NULL
    )
);

CREATE TABLE delay_policies (
    id TEXT PRIMARY KEY,
    response_id TEXT NOT NULL UNIQUE REFERENCES response_templates (id) ON DELETE CASCADE,
    delay_ms INTEGER NOT NULL DEFAULT 0 CHECK (delay_ms >= 0)
);

CREATE INDEX idx_api_definitions_service_id
    ON api_definitions (service_id);

CREATE INDEX idx_api_definitions_rest_lookup
    ON api_definitions (method, path)
    WHERE method IS NOT NULL AND path IS NOT NULL;

CREATE INDEX idx_api_definitions_soap_action
    ON api_definitions (soap_action)
    WHERE soap_action IS NOT NULL;

CREATE INDEX idx_response_templates_api_definition_id
    ON response_templates (api_definition_id);

CREATE INDEX idx_rules_api_definition_priority
    ON rules (api_definition_id, enabled, priority);

CREATE INDEX idx_rules_response_id
    ON rules (response_id);

CREATE INDEX idx_conditions_rule_id
    ON conditions (rule_id);

COMMIT;
