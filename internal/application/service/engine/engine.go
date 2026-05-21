package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"mock/internal/domain/contract"
	"mock/internal/domain/rule"
	"mock/internal/port"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Engine struct {
	Storage port.Storage
}

func NewEngine(storage port.Storage) *Engine {
	return &Engine{Storage: storage}
}

type Result struct {
	ApiDefinitionID string
	StatusCode      int
	Headers         map[string]string
	Body            string
	ContentType     string
	DelayMs         int
}

var (
	ErrAPINotFound      = errors.New("api definition not found")
	ErrRuleNotMatched   = errors.New("rule not matched")
	ErrResponseNotFound = errors.New("response template not found")
)

func (e *Engine) Handle(ctx context.Context, r InboundRequest) (*Result, error) {
	api, err := e.findAPIDefinition(ctx, r)
	if err != nil {
		return nil, err
	}
	if api == nil {
		return nil, ErrAPINotFound
	}

	rules, err := e.Storage.FindRulesByApiDefinition(ctx, api.ID)
	if err != nil {
		return nil, err
	}

	sort.SliceStable(rules, func(i, j int) bool {
		return rules[i].Priority < rules[j].Priority
	})

	for _, candidate := range rules {
		if !candidate.Enabled {
			continue
		}

		conditions, err := e.Storage.FindConditionsByRule(ctx, candidate.ID)
		if err != nil {
			return nil, err
		}

		if !matchRule(r, candidate, conditions) {
			continue
		}

		response, err := e.Storage.FindResponseByID(ctx, candidate.ResponseID)
		if err != nil {
			return nil, err
		}
		if response == nil {
			return nil, ErrResponseNotFound
		}

		result := mapResponse(api.ID, response)
		policy, err := e.Storage.FindDelayPolicyByResponseID(ctx, response.ID)
		if err != nil {
			return nil, err
		}
		if policy != nil {
			result.DelayMs = policy.DelayMs
		}

		return result, nil
	}

	return nil, ErrRuleNotMatched
}

func (e *Engine) findAPIDefinition(ctx context.Context, r InboundRequest) (*contract.ApiDefinition, error) {
	if r.IsSOAP() {
		service, err := e.Storage.FindServiceByBasePath(ctx, r.Path)
		if err != nil {
			return nil, err
		}

		if service == nil {
			return nil, nil
		}

		if r.SoapAction != nil && strings.TrimSpace(*r.SoapAction) != "" {
			api, err := e.Storage.FindDefBySOAPAction(ctx, service.ID, strings.TrimSpace(*r.SoapAction))
			if err != nil || api != nil {
				return api, err
			}
		}

		if operationName, ok := soapOperationName(r.Body); ok {
			api, err := e.Storage.FindDefByOperationName(ctx, service.ID, operationName)
			if err != nil || api != nil {
				return api, err
			}
		}
	}

	return e.Storage.FindDefByPath(ctx, r.Path, r.Method)
}

func mapResponse(apiDefinitionID string, response *contract.ResponseTemplate) *Result {
	headers := make(map[string]string, len(response.Headers))
	for key, value := range response.Headers {
		headers[key] = value
	}

	return &Result{
		ApiDefinitionID: apiDefinitionID,
		StatusCode:      response.StatusCode,
		Headers:         headers,
		Body:            response.Body,
		ContentType:     response.ContentType,
	}
}

func matchRule(request InboundRequest, candidate rule.Rule, conditions []rule.Condition) bool {
	if len(conditions) == 0 {
		return true
	}

	matched := 0
	for _, condition := range conditions {
		if matchCondition(request, condition) {
			matched++
		}
	}

	if candidate.MatchType == rule.ANY {
		return matched > 0
	}

	return matched == len(conditions)
}

func matchCondition(request InboundRequest, condition rule.Condition) bool {
	actual, exists := conditionValue(request, condition)
	if condition.Operator == rule.Exists {
		return exists
	}
	if !exists {
		return false
	}

	return compare(actual, condition.Value, condition.Operator)
}

func conditionValue(request InboundRequest, condition rule.Condition) (string, bool) {
	switch condition.Source {
	case rule.HeaderCondition:
		return firstValue(request.Headers, condition.Key)
	case rule.QueryCondition:
		return firstValue(request.Query, condition.Key)
	case rule.PathCondition:
		if condition.Key == "" || condition.Key == "path" {
			return request.Path, request.Path != ""
		}
		return "", false
	case rule.BodyJsonPathCondition:
		return lookupJSONPath(request.Body, condition.Key)
	case rule.XPathCondition:
		return lookupXMLPath(request.Body, condition.Key)
	case rule.CookieCondition:
		value, ok := request.Cookies[condition.Key]
		return value, ok
	case rule.ClientIPCondition:
		return request.ClientIP, request.ClientIP != ""
	default:
		return "", false
	}
}

func firstValue(values map[string][]string, key string) (string, bool) {
	direct, ok := values[key]
	if ok && len(direct) > 0 {
		return direct[0], true
	}

	for existingKey, existingValues := range values {
		if strings.EqualFold(existingKey, key) && len(existingValues) > 0 {
			return existingValues[0], true
		}
	}

	return "", false
}

func compare(actual string, expected string, operator rule.ConditionOperator) bool {
	switch operator {
	case rule.Eq:
		return actual == expected
	case rule.Neq:
		return actual != expected
	case rule.Contains:
		return strings.Contains(actual, expected)
	case rule.Regex:
		matched, err := regexp.MatchString(expected, actual)
		return err == nil && matched
	case rule.GreaterThan:
		return compareNumber(actual, expected, func(a, b float64) bool { return a > b })
	case rule.LessThan:
		return compareNumber(actual, expected, func(a, b float64) bool { return a < b })
	default:
		return false
	}
}

func compareNumber(actual string, expected string, fn func(float64, float64) bool) bool {
	actualNumber, err := strconv.ParseFloat(actual, 64)
	if err != nil {
		return false
	}

	expectedNumber, err := strconv.ParseFloat(expected, 64)
	if err != nil {
		return false
	}

	return fn(actualNumber, expectedNumber)
}

func lookupJSONPath(body []byte, path string) (string, bool) {
	if !strings.HasPrefix(path, "$.") {
		return "", false
	}

	var payload any
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", false
	}

	current := payload
	for _, part := range strings.Split(strings.TrimPrefix(path, "$."), ".") {
		object, ok := current.(map[string]any)
		if !ok {
			return "", false
		}

		current, ok = object[part]
		if !ok {
			return "", false
		}
	}

	return fmt.Sprint(current), true
}
func lookupXMLPath(body []byte, path string) (string, bool) {
	parts, descendantLookup, ok := xmlPathParts(path)
	if !ok {
		return "", false
	}

	root, err := parseXML(body)
	if err != nil {
		return "", false
	}

	current := root
	if descendantLookup {
		current = findDescendant(current, parts[0])
		if current == nil {
			return "", false
		}
		parts = parts[1:]
	} else if len(parts) > 0 && sameXMLName(current.Name, parts[0]) {
		parts = parts[1:]
	} else if len(parts) > 0 {
		current = findDescendant(current, parts[0])
		if current == nil {
			return "", false
		}
		parts = parts[1:]
	}

	for _, part := range parts {
		current = current.child(part)
		if current == nil {
			return "", false
		}
	}

	return strings.TrimSpace(current.Text), true
}

type xmlNode struct {
	Name     string
	Text     string
	Children []*xmlNode
}

func (n *xmlNode) child(name string) *xmlNode {
	for _, child := range n.Children {
		if sameXMLName(child.Name, name) {
			return child
		}
	}
	return nil
}

func parseXML(body []byte) (*xmlNode, error) {
	decoder := xml.NewDecoder(bytes.NewReader(body))
	var root *xmlNode
	var stack []*xmlNode

	for {
		token, err := decoder.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}

		switch item := token.(type) {
		case xml.StartElement:
			node := &xmlNode{Name: item.Name.Local}
			if len(stack) == 0 {
				root = node
			} else {
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, node)
			}
			stack = append(stack, node)
		case xml.CharData:
			if len(stack) == 0 {
				continue
			}
			text := strings.TrimSpace(string(item))
			if text == "" {
				continue
			}
			current := stack[len(stack)-1]
			if current.Text != "" {
				current.Text += " "
			}
			current.Text += text
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}

	if root == nil {
		return nil, errors.New("empty xml document")
	}

	return root, nil
}

func xmlPathParts(path string) ([]string, bool, bool) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, false, false
	}

	descendantLookup := strings.HasPrefix(path, "//")
	switch {
	case strings.HasPrefix(path, "$."):
		path = strings.TrimPrefix(path, "$.")
	case strings.HasPrefix(path, "$/"):
		path = strings.TrimPrefix(path, "$/")
	case strings.HasPrefix(path, "//"):
		path = strings.TrimPrefix(path, "//")
	case strings.HasPrefix(path, "/"):
		path = strings.TrimPrefix(path, "/")
	}

	separator := "."
	if strings.Contains(path, "/") {
		separator = "/"
	}

	rawParts := strings.Split(path, separator)
	parts := make([]string, 0, len(rawParts))
	for _, part := range rawParts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		parts = append(parts, localXMLName(part))
	}

	return parts, descendantLookup, len(parts) > 0
}

func findDescendant(node *xmlNode, name string) *xmlNode {
	if sameXMLName(node.Name, name) {
		return node
	}
	for _, child := range node.Children {
		if found := findDescendant(child, name); found != nil {
			return found
		}
	}
	return nil
}

func sameXMLName(actual string, expected string) bool {
	return localXMLName(actual) == localXMLName(expected)
}

func localXMLName(name string) string {
	if index := strings.LastIndex(name, ":"); index >= 0 {
		return name[index+1:]
	}
	return name
}

func soapOperationName(body []byte) (string, bool) {
	decoder := xml.NewDecoder(bytes.NewReader(body))
	inBody := false

	for {
		token, err := decoder.Token()
		if err != nil {
			return "", false
		}

		switch item := token.(type) {
		case xml.StartElement:
			if item.Name.Local == "Body" {
				inBody = true
				continue
			}
			if inBody && item.Name.Local != "" {
				return item.Name.Local, true
			}
		case xml.EndElement:
			if item.Name.Local == "Body" {
				return "", false
			}
		}
	}
}
