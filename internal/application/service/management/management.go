package management

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"mock/internal/domain/contract"
	"mock/internal/domain/delay"
	"mock/internal/domain/rule"
	"mock/internal/port"
)

type Service struct {
	storage port.ManagementStorage
}

func NewManagementService(storage port.ManagementStorage) *Service {
	return &Service{storage: storage}
}

func (s *Service) ListServices(ctx context.Context) ([]contract.Service, error) {
	return s.storage.ListServices(ctx)
}

func (s *Service) ListAPIs(ctx context.Context, serviceID string) ([]contract.ApiDefinition, error) {
	return s.storage.ListAPIDefinitions(ctx, serviceID)
}

func (s *Service) ListResponses(ctx context.Context, apiDefinitionID string) ([]contract.ResponseTemplate, error) {
	return s.storage.ListResponseTemplates(ctx, apiDefinitionID)
}

func (s *Service) ListRules(ctx context.Context, apiDefinitionID string) ([]rule.Rule, error) {
	return s.storage.ListRules(ctx, apiDefinitionID)
}

func (s *Service) ListConditions(ctx context.Context, ruleID string) ([]rule.Condition, error) {
	return s.storage.ListConditions(ctx, ruleID)
}

func (s *Service) ListDelays(ctx context.Context, responseID string) ([]delay.Policy, error) {
	return s.storage.ListDelayPolicies(ctx, responseID)
}

func (s *Service) CreateService(ctx context.Context, req CreateServiceRequest) (*contract.Service, error) {
	service := contract.Service{
		ID:       defaultID(req.ID, "svc", req.Name, req.BasePath),
		Protocol: req.Protocol,
		Name:     req.Name,
		BasePath: req.BasePath,
	}
	if service.Protocol == "" {
		service.Protocol = contract.REST
	}

	return &service, s.storage.SaveService(ctx, service)
}

func (s *Service) CreateAPI(ctx context.Context, req CreateAPIRequest) (*contract.ApiDefinition, error) {
	api := contract.ApiDefinition{
		ID:            defaultID(req.ID, "api", req.ServiceID, req.Method, req.Path, stringValue(req.OperationName)),
		ServiceId:     req.ServiceID,
		Name:          req.Name,
		Method:        strings.ToUpper(req.Method),
		Path:          req.Path,
		SoapAction:    req.SoapAction,
		OperationName: req.OperationName,
		ImportSource:  req.ImportSource,
	}
	if api.ImportSource == "" {
		api.ImportSource = contract.Manual
	}

	return &api, s.storage.SaveAPIDefinition(ctx, api)
}

func (s *Service) CreateResponse(ctx context.Context, req CreateResponseRequest) (*contract.ResponseTemplate, error) {
	response := contract.ResponseTemplate{
		ID:              defaultID(req.ID, "res", req.ApiDefinitionID, req.Name),
		ApiDefinitionID: req.ApiDefinitionID,
		Name:            req.Name,
		StatusCode:      req.StatusCode,
		Headers:         req.Headers,
		Body:            req.Body,
		ContentType:     req.ContentType,
	}
	if response.StatusCode == 0 {
		response.StatusCode = 200
	}
	if response.Headers == nil {
		response.Headers = map[string]string{}
	}
	if response.ContentType == "" {
		response.ContentType = "application/json"
	}

	return &response, s.storage.SaveResponseTemplate(ctx, response)
}

func (s *Service) CreateRule(ctx context.Context, req CreateRuleRequest) (*rule.Rule, error) {
	matchType := req.MatchType
	if matchType == "" {
		matchType = rule.ALL
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	item := rule.Rule{
		ID:              defaultID(req.ID, "rule", req.ApiDefinitionID, req.Name),
		ApiDefinitionID: req.ApiDefinitionID,
		Name:            req.Name,
		Priority:        req.Priority,
		Enabled:         enabled,
		MatchType:       matchType,
		ResponseID:      req.ResponseID,
	}

	return &item, s.storage.SaveRule(ctx, item)
}

func (s *Service) CreateCondition(ctx context.Context, req CreateConditionRequest) (*rule.Condition, error) {
	condition := rule.Condition{
		ID:       defaultID(req.ID, "cond", req.RuleID, string(req.Source), req.Key),
		RuleID:   req.RuleID,
		Source:   req.Source,
		Operator: req.Operator,
		Key:      req.Key,
		Value:    req.Value,
	}

	return &condition, s.storage.SaveCondition(ctx, condition)
}

func (s *Service) CreateDelay(ctx context.Context, req CreateDelayRequest) (*delay.Policy, error) {
	policy := delay.Policy{
		ID:         defaultID(req.ID, "delay", req.ResponseID),
		ResponseID: req.ResponseID,
		DelayMs:    req.DelayMs,
	}

	return &policy, s.storage.SaveDelayPolicy(ctx, policy)
}

func (s *Service) ImportOpenAPI(ctx context.Context, req ImportOpenAPIRequest) (*ImportResult, error) {
	var document openAPIDocument
	if err := json.Unmarshal(req.Document, &document); err != nil {
		return nil, err
	}

	name := firstNonEmpty(req.Name, document.Info.Title, "Imported OpenAPI")
	basePath := firstNonEmpty(req.BasePath, openAPIBasePath(document.Servers))
	service := contract.Service{
		ID:       defaultID(req.ServiceID, "svc", name, basePath),
		Protocol: contract.REST,
		Name:     name,
		BasePath: basePath,
	}
	if err := s.storage.SaveService(ctx, service); err != nil {
		return nil, err
	}

	var apiIDs []string
	paths := sortedMapKeys(document.Paths)
	for _, path := range paths {
		methods := document.Paths[path]
		for _, method := range sortedMapKeys(methods) {
			if !isHTTPMethod(method) {
				continue
			}

			operation := methods[method]
			apiPath := joinPath(basePath, path)
			apiID := defaultID("", "api", service.ID, method, apiPath)
			api := contract.ApiDefinition{
				ID:           apiID,
				ServiceId:    service.ID,
				Name:         firstNonEmpty(operation.OperationID, operation.Summary, strings.ToUpper(method)+" "+apiPath),
				Method:       strings.ToUpper(method),
				Path:         apiPath,
				ImportSource: contract.OpenApiSource,
			}
			if err := s.storage.SaveAPIDefinition(ctx, api); err != nil {
				return nil, err
			}
			apiIDs = append(apiIDs, api.ID)

			if schema := operation.RequestSchema(); schema != "" {
				if err := s.storage.SaveAPISchema(ctx, port.ApiSchema{
					ID:              defaultID("", "schema", api.ID, "request"),
					ApiDefinitionID: api.ID,
					Direction:       port.RequestSchema,
					Type:            contract.JSON,
					RawSchema:       schema,
				}); err != nil {
					return nil, err
				}
			}
			if schema := operation.ResponseSchema(); schema != "" {
				if err := s.storage.SaveAPISchema(ctx, port.ApiSchema{
					ID:              defaultID("", "schema", api.ID, "response"),
					ApiDefinitionID: api.ID,
					Direction:       port.ResponseSchema,
					Type:            contract.JSON,
					RawSchema:       schema,
				}); err != nil {
					return nil, err
				}
			}
		}
	}

	return &ImportResult{ServiceID: service.ID, APIIDs: apiIDs}, nil
}

func (s *Service) ImportWSDL(ctx context.Context, req ImportWSDLRequest) (*ImportResult, error) {
	var document wsdlDefinitions
	if err := xml.Unmarshal([]byte(req.Document), &document); err != nil {
		return nil, err
	}

	name := firstNonEmpty(req.Name, document.Name, "Imported WSDL")
	service := contract.Service{
		ID:       defaultID(req.ServiceID, "svc", name, req.BasePath),
		Protocol: contract.SOAP,
		Name:     name,
		BasePath: req.BasePath,
	}
	if err := s.storage.SaveService(ctx, service); err != nil {
		return nil, err
	}

	soapActions := document.SOAPActions()
	operationNames := document.OperationNames()
	var apiIDs []string
	for _, operationName := range operationNames {
		operation := operationName
		soapAction := soapActions[operationName]
		api := contract.ApiDefinition{
			ID:            defaultID("", "api", service.ID, operationName, soapAction),
			ServiceId:     service.ID,
			Name:          operationName,
			SoapAction:    optionalString(soapAction),
			OperationName: &operation,
			ImportSource:  contract.WSDL,
		}
		if err := s.storage.SaveAPIDefinition(ctx, api); err != nil {
			return nil, err
		}

		response := contract.ResponseTemplate{
			ID:              defaultID("", "res", api.ID, "default-soap"),
			ApiDefinitionID: api.ID,
			Name:            operationName + " default SOAP response",
			StatusCode:      200,
			Headers: map[string]string{
				"x-mock-import": "wsdl",
			},
			Body:        document.SOAPResponse(operationName),
			ContentType: "text/xml",
		}
		if err := s.storage.SaveResponseTemplate(ctx, response); err != nil {
			return nil, err
		}

		defaultRule := rule.Rule{
			ID:              defaultID("", "rule", api.ID, "default"),
			ApiDefinitionID: api.ID,
			Name:            operationName + " default response",
			Priority:        100,
			Enabled:         true,
			MatchType:       rule.ALL,
			ResponseID:      response.ID,
		}
		if err := s.storage.SaveRule(ctx, defaultRule); err != nil {
			return nil, err
		}

		apiIDs = append(apiIDs, api.ID)
	}

	return &ImportResult{ServiceID: service.ID, APIIDs: apiIDs}, nil
}

func (o openAPIOperation) RequestSchema() string {
	return firstSchema(o.RequestBody.Content)
}

func (o openAPIOperation) ResponseSchema() string {
	statuses := sortedMapKeys(o.Responses)
	for _, status := range statuses {
		if strings.HasPrefix(status, "2") {
			if schema := firstSchema(o.Responses[status].Content); schema != "" {
				return schema
			}
		}
	}
	return ""
}

func firstSchema(content map[string]openAPIMediaType) string {
	for _, contentType := range []string{"application/json", "text/json"} {
		if media, ok := content[contentType]; ok && len(media.Schema) > 0 {
			return string(media.Schema)
		}
	}
	for _, media := range content {
		if len(media.Schema) > 0 {
			return string(media.Schema)
		}
	}
	return ""
}

const maxSOAPTemplateDepth = 6

func (d wsdlDefinitions) SOAPActions() map[string]string {
	actions := make(map[string]string)
	for _, binding := range d.Bindings {
		for _, operation := range binding.Operations {
			if operation.Name != "" {
				actions[operation.Name] = operation.SOAP.SOAPAction
			}
		}
	}
	return actions
}

func (d wsdlDefinitions) OperationNames() []string {
	seen := make(map[string]struct{})
	for _, portType := range d.PortTypes {
		for _, operation := range portType.Operations {
			if operation.Name != "" {
				seen[operation.Name] = struct{}{}
			}
		}
	}
	for _, binding := range d.Bindings {
		for _, operation := range binding.Operations {
			if operation.Name != "" {
				seen[operation.Name] = struct{}{}
			}
		}
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (d wsdlDefinitions) SOAPResponse(operationName string) string {
	body := d.soapResponseBody(operationName)
	return `<?xml version="1.0" encoding="UTF-8"?>` +
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">` +
		`<soapenv:Header/>` +
		`<soapenv:Body>` +
		body +
		`</soapenv:Body>` +
		`</soapenv:Envelope>`
}

func (d wsdlDefinitions) soapResponseBody(operationName string) string {
	index := newWSDLSchemaIndex(d)
	if message, ok := d.outputMessage(operationName); ok {
		var builder strings.Builder
		for _, part := range message.Parts {
			if part.Element != "" {
				if element, ok := index.element(qNameLocal(part.Element)); ok {
					builder.WriteString(index.renderElement(element, true))
					continue
				}
				builder.WriteString(index.renderNamedRoot(qNameLocal(part.Element), d.TargetNamespace, ""))
				continue
			}
			if part.Type != "" {
				name := firstNonEmpty(part.Name, operationName+"Response")
				builder.WriteString(index.renderNamedRoot(name, d.TargetNamespace, part.Type))
				continue
			}
		}
		if builder.Len() > 0 {
			return builder.String()
		}
	}

	responseName := xmlName(operationName + "Response")
	return index.renderNamedRoot(responseName, d.TargetNamespace, "")
}

func (d wsdlDefinitions) outputMessage(operationName string) (wsdlMessage, bool) {
	outputName := ""
	for _, portType := range d.PortTypes {
		for _, operation := range portType.Operations {
			if operation.Name == operationName {
				outputName = qNameLocal(operation.Output.Message)
				break
			}
		}
		if outputName != "" {
			break
		}
	}
	if outputName == "" {
		return wsdlMessage{}, false
	}

	for _, message := range d.Messages {
		if message.Name == outputName {
			return message, true
		}
	}
	return wsdlMessage{}, false
}

type wsdlSchemaIndex struct {
	targetNamespace string
	elements        map[string]xsdElement
	complexTypes    map[string]xsdComplexType
}

func newWSDLSchemaIndex(definitions wsdlDefinitions) wsdlSchemaIndex {
	index := wsdlSchemaIndex{
		targetNamespace: definitions.TargetNamespace,
		elements:        map[string]xsdElement{},
		complexTypes:    map[string]xsdComplexType{},
	}
	for _, types := range definitions.Types {
		for _, schema := range types.Schemas {
			for _, element := range schema.Elements {
				if element.Name != "" {
					index.elements[element.Name] = element
				}
			}
			for _, complexType := range schema.ComplexTypes {
				if complexType.Name != "" {
					index.complexTypes[complexType.Name] = complexType
				}
			}
		}
	}
	return index
}

func (i wsdlSchemaIndex) element(name string) (xsdElement, bool) {
	element, ok := i.elements[name]
	return element, ok
}

func (i wsdlSchemaIndex) renderNamedRoot(name string, namespace string, typeName string) string {
	element := xsdElement{Name: name, Type: typeName}
	return i.renderElementWithNamespace(element, namespace, true, newWSDLRenderState())
}

func (i wsdlSchemaIndex) renderElement(element xsdElement, root bool) string {
	return i.renderElementWithNamespace(element, i.targetNamespace, root, newWSDLRenderState())
}

func (i wsdlSchemaIndex) renderElementWithNamespace(element xsdElement, namespace string, root bool, state *wsdlRenderState) string {
	name := xmlName(firstNonEmpty(element.Name, qNameLocal(element.Ref), "value"))
	tagName := name
	if root && namespace != "" {
		tagName = "ns2:" + name
	}

	var builder strings.Builder
	builder.WriteString("<")
	builder.WriteString(tagName)
	if root && namespace != "" {
		builder.WriteString(` xmlns:ns2="`)
		builder.WriteString(xmlAttributeValue(namespace))
		builder.WriteString(`"`)
	}
	builder.WriteString(">")
	builder.WriteString(i.renderElementValue(element, state))
	builder.WriteString("</")
	builder.WriteString(tagName)
	builder.WriteString(">")
	return builder.String()
}

func (i wsdlSchemaIndex) renderElementValue(element xsdElement, state *wsdlRenderState) string {
	if len(element.ComplexType.childElements()) > 0 {
		if !state.enterInline() {
			return ""
		}
		defer state.exitInline()
		return i.renderComplexType(element.ComplexType, state)
	}
	typeName := qNameLocal(element.Type)
	if complexType, ok := i.complexTypes[typeName]; ok {
		if !state.enterType(typeName) {
			return ""
		}
		defer state.exitType(typeName)
		return i.renderComplexType(complexType, state)
	}
	return sampleValueForXSDType(element.Type)
}

func (i wsdlSchemaIndex) renderComplexType(complexType xsdComplexType, state *wsdlRenderState) string {
	var builder strings.Builder
	for _, child := range complexType.childElements() {
		builder.WriteString(i.renderElementWithNamespace(child, i.targetNamespace, false, state))
	}
	return builder.String()
}

type wsdlRenderState struct {
	depth int
	seen  map[string]int
}

func newWSDLRenderState() *wsdlRenderState {
	return &wsdlRenderState{seen: map[string]int{}}
}

func (s *wsdlRenderState) enterInline() bool {
	if s.depth >= maxSOAPTemplateDepth {
		return false
	}
	s.depth++
	return true
}

func (s *wsdlRenderState) exitInline() {
	if s.depth > 0 {
		s.depth--
	}
}

func (s *wsdlRenderState) enterType(typeName string) bool {
	if typeName == "" || s.depth >= maxSOAPTemplateDepth || s.seen[typeName] > 0 {
		return false
	}
	s.seen[typeName]++
	s.depth++
	return true
}

func (s *wsdlRenderState) exitType(typeName string) {
	if typeName != "" && s.seen[typeName] > 0 {
		s.seen[typeName]--
	}
	if s.depth > 0 {
		s.depth--
	}
}

func (t xsdComplexType) childElements() []xsdElement {
	if len(t.Sequence.Elements) > 0 {
		return t.Sequence.Elements
	}
	if len(t.All.Elements) > 0 {
		return t.All.Elements
	}
	return t.Choice.Elements
}

func sampleValueForXSDType(typeName string) string {
	switch qNameLocal(typeName) {
	case "boolean":
		return "false"
	case "byte", "decimal", "double", "float", "int", "integer", "long", "negativeInteger", "nonNegativeInteger", "nonPositiveInteger", "positiveInteger", "short", "unsignedByte", "unsignedInt", "unsignedLong", "unsignedShort":
		return "0"
	case "date":
		return "2026-01-01"
	case "dateTime":
		return "2026-01-01T00:00:00Z"
	default:
		return "string"
	}
}

func qNameLocal(value string) string {
	if index := strings.LastIndex(value, ":"); index >= 0 {
		return value[index+1:]
	}
	return value
}

func defaultID(existing string, prefix string, parts ...string) string {
	if existing != "" {
		return existing
	}
	sum := sha1.Sum([]byte(strings.Join(parts, "|")))
	return prefix + "-" + hex.EncodeToString(sum[:])[:12]
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func xmlAttributeValue(value string) string {
	var builder strings.Builder
	_ = xml.EscapeText(&builder, []byte(value))
	return builder.String()
}

func xmlName(value string) string {
	var builder strings.Builder
	for index, item := range value {
		valid := item == '_' ||
			item == '-' ||
			item == '.' ||
			(item >= '0' && item <= '9') ||
			(item >= 'A' && item <= 'Z') ||
			(item >= 'a' && item <= 'z')

		if !valid {
			item = '_'
		}
		if index == 0 && !((item >= 'A' && item <= 'Z') || (item >= 'a' && item <= 'z') || item == '_') {
			builder.WriteRune('_')
		}
		builder.WriteRune(item)
	}
	if builder.Len() == 0 {
		return "MockResponse"
	}
	return builder.String()
}

func sortedMapKeys[V any](items map[string]V) []string {
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func isHTTPMethod(method string) bool {
	switch strings.ToUpper(method) {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		return true
	default:
		return false
	}
}

func openAPIBasePath(servers []openAPIServer) string {
	if len(servers) == 0 {
		return ""
	}
	parsed, err := url.Parse(servers[0].URL)
	if err != nil {
		return ""
	}
	return parsed.Path
}

var slashRe = regexp.MustCompile(`/+`)

func joinPath(basePath string, path string) string {
	joined := "/" + strings.Trim(basePath, "/") + "/" + strings.Trim(path, "/")
	joined = slashRe.ReplaceAllString(joined, "/")
	if joined == "/" {
		return path
	}
	return joined
}
