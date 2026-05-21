package port

import (
	"context"

	"mock/internal/domain/contract"
	"mock/internal/domain/delay"
	"mock/internal/domain/rule"
)

type SchemaDirection string

const (
	RequestSchema  SchemaDirection = "REQUEST"
	ResponseSchema SchemaDirection = "RESPONSE"
)

type ApiSchema struct {
	ID              string
	ApiDefinitionID string
	Direction       SchemaDirection
	Type            contract.PayloadType
	RawSchema       string
}

type ManagementStorage interface {
	ListServices(ctx context.Context) ([]contract.Service, error)
	ListAPIDefinitions(ctx context.Context, serviceID string) ([]contract.ApiDefinition, error)
	ListResponseTemplates(ctx context.Context, apiDefinitionID string) ([]contract.ResponseTemplate, error)
	ListRules(ctx context.Context, apiDefinitionID string) ([]rule.Rule, error)
	ListConditions(ctx context.Context, ruleID string) ([]rule.Condition, error)
	ListDelayPolicies(ctx context.Context, responseID string) ([]delay.Policy, error)

	SaveService(ctx context.Context, service contract.Service) error
	SaveAPIDefinition(ctx context.Context, api contract.ApiDefinition) error
	SaveAPISchema(ctx context.Context, schema ApiSchema) error
	SaveResponseTemplate(ctx context.Context, response contract.ResponseTemplate) error
	SaveRule(ctx context.Context, rule rule.Rule) error
	SaveCondition(ctx context.Context, condition rule.Condition) error
	SaveDelayPolicy(ctx context.Context, policy delay.Policy) error
}
