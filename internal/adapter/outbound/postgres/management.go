package postgres

import (
	"context"
	"encoding/json"

	"mock/internal/domain/contract"
	"mock/internal/domain/delay"
	"mock/internal/domain/rule"
	"mock/internal/port"
)

type apiDefinitionRow struct {
	ID            string
	ServiceId     string
	Name          string
	Method        *string
	Path          *string
	SoapAction    *string
	OperationName *string
	ImportSource  contract.ImportSource
}

func (r apiDefinitionRow) apiDefinition() contract.ApiDefinition {
	api := contract.ApiDefinition{
		ID:            r.ID,
		ServiceId:     r.ServiceId,
		Name:          r.Name,
		SoapAction:    r.SoapAction,
		OperationName: r.OperationName,
		ImportSource:  r.ImportSource,
	}
	if r.Method != nil {
		api.Method = *r.Method
	}
	if r.Path != nil {
		api.Path = *r.Path
	}
	return api
}

type responseTemplateRow struct {
	ID              string
	ApiDefinitionID string
	Name            string
	StatusCode      int
	Headers         string
	Body            string
	ContentType     string
}

func (r responseTemplateRow) responseTemplate() (contract.ResponseTemplate, error) {
	response := contract.ResponseTemplate{
		ID:              r.ID,
		ApiDefinitionID: r.ApiDefinitionID,
		Name:            r.Name,
		StatusCode:      r.StatusCode,
		Headers:         map[string]string{},
		Body:            r.Body,
		ContentType:     r.ContentType,
	}
	if r.Headers != "" {
		if err := json.Unmarshal([]byte(r.Headers), &response.Headers); err != nil {
			return contract.ResponseTemplate{}, err
		}
	}
	return response, nil
}

func (s *Storage) ListServices(ctx context.Context) ([]contract.Service, error) {
	var services []contract.Service
	_, err := s.db.QueryContext(
		ctx,
		&services,
		`
			SELECT id, protocol, name, base_path
			FROM services
			ORDER BY name ASC, id ASC
		`,
	)
	return services, err
}

func (s *Storage) ListAPIDefinitions(ctx context.Context, serviceID string) ([]contract.ApiDefinition, error) {
	var rows []apiDefinitionRow
	query := `
		SELECT
			id,
			service_id,
			name,
			method,
			path,
			soap_action,
			operation_name,
			import_source
		FROM api_definitions
	`
	var params []any
	if serviceID != "" {
		query += ` WHERE service_id = ?`
		params = append(params, serviceID)
	}
	query += ` ORDER BY service_id ASC, path ASC, operation_name ASC, method ASC, id ASC`

	_, err := s.db.QueryContext(ctx, &rows, query, params...)
	if err != nil {
		return nil, err
	}

	apis := make([]contract.ApiDefinition, 0, len(rows))
	for _, row := range rows {
		apis = append(apis, row.apiDefinition())
	}

	return apis, nil
}

func (s *Storage) ListResponseTemplates(ctx context.Context, apiDefinitionID string) ([]contract.ResponseTemplate, error) {
	var rows []responseTemplateRow
	query := `
		SELECT
			id,
			api_definition_id,
			name,
			status_code,
			headers,
			body,
			content_type
		FROM response_templates
	`
	var params []any
	if apiDefinitionID != "" {
		query += ` WHERE api_definition_id = ?`
		params = append(params, apiDefinitionID)
	}
	query += ` ORDER BY api_definition_id ASC, name ASC, id ASC`

	_, err := s.db.QueryContext(ctx, &rows, query, params...)
	if err != nil {
		return nil, err
	}

	responses := make([]contract.ResponseTemplate, 0, len(rows))
	for _, row := range rows {
		response, err := row.responseTemplate()
		if err != nil {
			return nil, err
		}
		responses = append(responses, response)
	}

	return responses, nil
}

func (s *Storage) ListRules(ctx context.Context, apiDefinitionID string) ([]rule.Rule, error) {
	query := `
		SELECT id, api_definition_id, name, priority, enabled, match_type, response_id
		FROM rules
	`
	var params []any
	if apiDefinitionID != "" {
		query += ` WHERE api_definition_id = ?`
		params = append(params, apiDefinitionID)
	}
	query += ` ORDER BY api_definition_id ASC, priority ASC, id ASC`

	var rules []rule.Rule
	_, err := s.db.QueryContext(ctx, &rules, query, params...)
	return rules, err
}

func (s *Storage) ListConditions(ctx context.Context, ruleID string) ([]rule.Condition, error) {
	query := `
		SELECT id, rule_id, source, operator, key, value
		FROM conditions
	`
	var params []any
	if ruleID != "" {
		query += ` WHERE rule_id = ?`
		params = append(params, ruleID)
	}
	query += ` ORDER BY rule_id ASC, id ASC`

	var conditions []rule.Condition
	_, err := s.db.QueryContext(ctx, &conditions, query, params...)
	return conditions, err
}

func (s *Storage) ListDelayPolicies(ctx context.Context, responseID string) ([]delay.Policy, error) {
	query := `
		SELECT id, response_id, delay_ms
		FROM delay_policies
	`
	var params []any
	if responseID != "" {
		query += ` WHERE response_id = ?`
		params = append(params, responseID)
	}
	query += ` ORDER BY response_id ASC, id ASC`

	var policies []delay.Policy
	_, err := s.db.QueryContext(ctx, &policies, query, params...)
	return policies, err
}

func (s *Storage) SaveService(ctx context.Context, service contract.Service) error {
	_, err := s.db.ExecContext(
		ctx,
		`
			INSERT INTO services (
				id,
				protocol,
				name,
				base_path
			) VALUES (?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET
				protocol = EXCLUDED.protocol,
				name = EXCLUDED.name,
				base_path = EXCLUDED.base_path
		`,
		service.ID,
		service.Protocol,
		service.Name,
		service.BasePath,
	)
	return err
}

func (s *Storage) SaveAPIDefinition(ctx context.Context, api contract.ApiDefinition) error {
	_, err := s.db.ExecContext(
		ctx,
		`
			INSERT INTO api_definitions (
				id,
				service_id,
				name,
				method,
				path,
				soap_action,
				operation_name,
				import_source
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET
				service_id = EXCLUDED.service_id,
				name = EXCLUDED.name,
				method = EXCLUDED.method,
				path = EXCLUDED.path,
				soap_action = EXCLUDED.soap_action,
				operation_name = EXCLUDED.operation_name,
				import_source = EXCLUDED.import_source
		`,
		api.ID,
		api.ServiceId,
		api.Name,
		emptyAsNil(api.Method),
		emptyAsNil(api.Path),
		api.SoapAction,
		api.OperationName,
		api.ImportSource,
	)
	return err
}

func (s *Storage) SaveAPISchema(ctx context.Context, schema port.ApiSchema) error {
	_, err := s.db.ExecContext(
		ctx,
		`
			INSERT INTO api_schemas (
				id,
				api_definition_id,
				direction,
				payload_type,
				raw_schema
			) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (api_definition_id, direction) DO UPDATE SET
				id = EXCLUDED.id,
				payload_type = EXCLUDED.payload_type,
				raw_schema = EXCLUDED.raw_schema
		`,
		schema.ID,
		schema.ApiDefinitionID,
		schema.Direction,
		schema.Type,
		schema.RawSchema,
	)
	return err
}

func (s *Storage) SaveResponseTemplate(ctx context.Context, response contract.ResponseTemplate) error {
	headers, err := json.Marshal(response.Headers)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(
		ctx,
		`
			INSERT INTO response_templates (
				id,
				api_definition_id,
				name,
				status_code,
				headers,
				body,
				content_type
			) VALUES (?, ?, ?, ?, ?::jsonb, ?, ?)
			ON CONFLICT (id) DO UPDATE SET
				api_definition_id = EXCLUDED.api_definition_id,
				name = EXCLUDED.name,
				status_code = EXCLUDED.status_code,
				headers = EXCLUDED.headers,
				body = EXCLUDED.body,
				content_type = EXCLUDED.content_type
		`,
		response.ID,
		response.ApiDefinitionID,
		response.Name,
		response.StatusCode,
		string(headers),
		response.Body,
		response.ContentType,
	)
	return err
}

func (s *Storage) SaveRule(ctx context.Context, rule rule.Rule) error {
	_, err := s.db.ExecContext(
		ctx,
		`
			INSERT INTO rules (
				id,
				api_definition_id,
				name,
				priority,
				enabled,
				match_type,
				response_id
			) VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET
				api_definition_id = EXCLUDED.api_definition_id,
				name = EXCLUDED.name,
				priority = EXCLUDED.priority,
				enabled = EXCLUDED.enabled,
				match_type = EXCLUDED.match_type,
				response_id = EXCLUDED.response_id
		`,
		rule.ID,
		rule.ApiDefinitionID,
		rule.Name,
		rule.Priority,
		rule.Enabled,
		rule.MatchType,
		rule.ResponseID,
	)
	return err
}

func (s *Storage) SaveCondition(ctx context.Context, condition rule.Condition) error {
	_, err := s.db.ExecContext(
		ctx,
		`
			INSERT INTO conditions (
				id,
				rule_id,
				source,
				operator,
				key,
				value
			) VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET
				rule_id = EXCLUDED.rule_id,
				source = EXCLUDED.source,
				operator = EXCLUDED.operator,
				key = EXCLUDED.key,
				value = EXCLUDED.value
		`,
		condition.ID,
		condition.RuleID,
		condition.Source,
		condition.Operator,
		condition.Key,
		condition.Value,
	)
	return err
}

func (s *Storage) SaveDelayPolicy(ctx context.Context, policy delay.Policy) error {
	_, err := s.db.ExecContext(
		ctx,
		`
			INSERT INTO delay_policies (
				id,
				response_id,
				delay_ms
			) VALUES (?, ?, ?)
			ON CONFLICT (response_id) DO UPDATE SET
				id = EXCLUDED.id,
				delay_ms = EXCLUDED.delay_ms
		`,
		policy.ID,
		policy.ResponseID,
		policy.DelayMs,
	)
	return err
}

func emptyAsNil(value string) any {
	if value == "" {
		return nil
	}
	return value
}
