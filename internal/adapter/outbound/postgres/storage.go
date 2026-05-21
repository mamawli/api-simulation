package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/go-pg/pg/v10"
	"mock/internal/domain/contract"
	"mock/internal/domain/delay"
	"mock/internal/domain/rule"
)

type Storage struct {
	db *pg.DB
}

func NewStorage(db *pg.DB) *Storage {
	return &Storage{db: db}
}

func (s *Storage) FindDefByPath(ctx context.Context, path string, method string) (*contract.ApiDefinition, error) {
	return s.findAPIDefinition(
		ctx,
		`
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
			WHERE path = ?
			  AND method = ?
			LIMIT 1
		`,
		path,
		method,
	)
}

func (s *Storage) FindServiceByBasePath(ctx context.Context, basePath string) (*contract.Service, error) {
	var service contract.Service

	_, err := s.db.QueryOneContext(
		ctx,
		pg.Scan(
			&service.ID,
			&service.Protocol,
			&service.Name,
			&service.BasePath,
		),
		`
			SELECT
				id,
				protocol,
				name,
				base_path
			FROM services
			WHERE base_path = ?
			LIMIT 1
		`,
		basePath,
	)
	if errors.Is(err, pg.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &service, nil
}

func (s *Storage) FindDefBySOAPAction(ctx context.Context, serviceID string, soapAction string) (*contract.ApiDefinition, error) {
	return s.findAPIDefinition(
		ctx,
		`
			SELECT
				a.id,
				a.service_id,
				a.name,
				a.method,
				a.path,
				a.soap_action,
				a.operation_name,
				a.import_source
			FROM api_definitions AS a
			WHERE a.service_id = ?
			  AND a.soap_action = ?
			LIMIT 1
		`,
		serviceID,
		soapAction,
	)
}

func (s *Storage) FindDefByOperationName(ctx context.Context, serviceID string, operationName string) (*contract.ApiDefinition, error) {
	return s.findAPIDefinition(
		ctx,
		`
			SELECT
				a.id,
				a.service_id,
				a.name,
				a.method,
				a.path,
				a.soap_action,
				a.operation_name,
				a.import_source
			FROM api_definitions AS a
			WHERE a.service_id = ?
			  AND a.operation_name = ?
			LIMIT 1
		`,
		serviceID,
		operationName,
	)
}

func (s *Storage) findAPIDefinition(ctx context.Context, query string, params ...any) (*contract.ApiDefinition, error) {
	var api contract.ApiDefinition
	var method sql.NullString
	var path sql.NullString
	var soapAction sql.NullString
	var operationName sql.NullString

	_, err := s.db.QueryOneContext(
		ctx,
		pg.Scan(
			&api.ID,
			&api.ServiceId,
			&api.Name,
			&method,
			&path,
			&soapAction,
			&operationName,
			&api.ImportSource,
		),
		query,
		params...,
	)
	if errors.Is(err, pg.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if method.Valid {
		api.Method = method.String
	}
	if path.Valid {
		api.Path = path.String
	}
	if soapAction.Valid {
		api.SoapAction = &soapAction.String
	}
	if operationName.Valid {
		api.OperationName = &operationName.String
	}

	return &api, nil
}

func (s *Storage) FindRulesByApiDefinition(ctx context.Context, apiDefinitionID string) ([]rule.Rule, error) {
	var rules []rule.Rule

	_, err := s.db.QueryContext(
		ctx,
		&rules,
		`
			SELECT
				id,
				api_definition_id,
				name,
				priority,
				enabled,
				match_type,
				response_id
			FROM rules
			WHERE api_definition_id = ?
			ORDER BY priority ASC
		`,
		apiDefinitionID,
	)
	if err != nil {
		return nil, err
	}

	return rules, nil
}

func (s *Storage) FindConditionsByRule(ctx context.Context, ruleID string) ([]rule.Condition, error) {
	var conditions []rule.Condition

	_, err := s.db.QueryContext(
		ctx,
		&conditions,
		`
			SELECT
				id,
				rule_id,
				source,
				operator,
				key,
				value
			FROM conditions
			WHERE rule_id = ?
			ORDER BY id ASC
		`,
		ruleID,
	)
	if err != nil {
		return nil, err
	}

	return conditions, nil
}

func (s *Storage) FindResponseByID(ctx context.Context, responseID string) (*contract.ResponseTemplate, error) {
	var response contract.ResponseTemplate
	var headers string

	_, err := s.db.QueryOneContext(
		ctx,
		pg.Scan(
			&response.ID,
			&response.ApiDefinitionID,
			&response.Name,
			&response.StatusCode,
			&headers,
			&response.Body,
			&response.ContentType,
		),
		`
			SELECT
				id,
				api_definition_id,
				name,
				status_code,
				headers,
				body,
				content_type
			FROM response_templates
			WHERE id = ?
			LIMIT 1
		`,
		responseID,
	)
	if errors.Is(err, pg.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	response.Headers = make(map[string]string)
	if headers != "" {
		if err := json.Unmarshal([]byte(headers), &response.Headers); err != nil {
			return nil, err
		}
	}

	return &response, nil
}

func (s *Storage) FindDelayPolicyByResponseID(ctx context.Context, responseID string) (*delay.Policy, error) {
	var policy delay.Policy

	_, err := s.db.QueryOneContext(
		ctx,
		pg.Scan(
			&policy.ID,
			&policy.ResponseID,
			&policy.DelayMs,
		),
		`
			SELECT
				id,
				response_id,
				delay_ms
			FROM delay_policies
			WHERE response_id = ?
			LIMIT 1
		`,
		responseID,
	)
	if errors.Is(err, pg.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &policy, nil
}
