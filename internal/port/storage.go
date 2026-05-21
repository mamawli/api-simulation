package port

import (
	"context"
	"mock/internal/domain/contract"
	"mock/internal/domain/delay"
	"mock/internal/domain/rule"
)

type Storage interface {
	FindDefByPath(ctx context.Context, path string, method string) (*contract.ApiDefinition, error)
	FindServiceByBasePath(ctx context.Context, basePath string) (*contract.Service, error)
	FindDefBySOAPAction(ctx context.Context, serviceID string, soapAction string) (*contract.ApiDefinition, error)
	FindDefByOperationName(ctx context.Context, serviceID string, operationName string) (*contract.ApiDefinition, error)
	FindRulesByApiDefinition(ctx context.Context, apiDefinitionID string) ([]rule.Rule, error)
	FindConditionsByRule(ctx context.Context, ruleID string) ([]rule.Condition, error)
	FindResponseByID(ctx context.Context, responseID string) (*contract.ResponseTemplate, error)
	FindDelayPolicyByResponseID(ctx context.Context, responseID string) (*delay.Policy, error)
}
