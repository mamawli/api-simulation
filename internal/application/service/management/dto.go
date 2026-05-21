package management

import (
	"encoding/json"
	"encoding/xml"
	"mock/internal/domain/contract"
	"mock/internal/domain/rule"
)

type CreateServiceRequest struct {
	ID       string                `json:"id"`
	Protocol contract.ProtocolType `json:"protocol"`
	Name     string                `json:"name"`
	BasePath string                `json:"basePath"`
}

type CreateAPIRequest struct {
	ID            string                `json:"id"`
	ServiceID     string                `json:"serviceId"`
	Name          string                `json:"name"`
	Method        string                `json:"method"`
	Path          string                `json:"path"`
	SoapAction    *string               `json:"soapAction"`
	OperationName *string               `json:"operationName"`
	ImportSource  contract.ImportSource `json:"importSource"`
}

type CreateResponseRequest struct {
	ID              string            `json:"id"`
	ApiDefinitionID string            `json:"apiDefinitionId"`
	Name            string            `json:"name"`
	StatusCode      int               `json:"statusCode"`
	Headers         map[string]string `json:"headers"`
	Body            string            `json:"body"`
	ContentType     string            `json:"contentType"`
}

type CreateRuleRequest struct {
	ID              string         `json:"id"`
	ApiDefinitionID string         `json:"apiDefinitionId"`
	Name            string         `json:"name"`
	Priority        int            `json:"priority"`
	Enabled         *bool          `json:"enabled"`
	MatchType       rule.MatchType `json:"matchType"`
	ResponseID      string         `json:"responseId"`
}

type CreateConditionRequest struct {
	ID       string                 `json:"id"`
	RuleID   string                 `json:"ruleId"`
	Source   rule.ConditionSource   `json:"source"`
	Operator rule.ConditionOperator `json:"operator"`
	Key      string                 `json:"key"`
	Value    string                 `json:"value"`
}

type CreateDelayRequest struct {
	ID         string `json:"id"`
	ResponseID string `json:"responseId"`
	DelayMs    int    `json:"delayMs"`
}

type ImportOpenAPIRequest struct {
	ServiceID string          `json:"serviceId"`
	Name      string          `json:"name"`
	BasePath  string          `json:"basePath"`
	Document  json.RawMessage `json:"document"`
}

type ImportWSDLRequest struct {
	ServiceID string `json:"serviceId"`
	Name      string `json:"name"`
	BasePath  string `json:"basePath"`
	Document  string `json:"document"`
}

type ImportResult struct {
	ServiceID string   `json:"serviceId"`
	APIIDs    []string `json:"apiIds"`
}

type openAPIDocument struct {
	Info    openAPIInfo                            `json:"info"`
	Servers []openAPIServer                        `json:"servers"`
	Paths   map[string]map[string]openAPIOperation `json:"paths"`
}

type openAPIInfo struct {
	Title string `json:"title"`
}

type openAPIServer struct {
	URL string `json:"url"`
}

type openAPIOperation struct {
	OperationID string                     `json:"operationId"`
	Summary     string                     `json:"summary"`
	RequestBody openAPIRequestBody         `json:"requestBody"`
	Responses   map[string]openAPIResponse `json:"responses"`
}

type openAPIRequestBody struct {
	Content map[string]openAPIMediaType `json:"content"`
}

type openAPIResponse struct {
	Content map[string]openAPIMediaType `json:"content"`
}

type openAPIMediaType struct {
	Schema json.RawMessage `json:"schema"`
}

type wsdlDefinitions struct {
	XMLName         xml.Name       `xml:"definitions"`
	Name            string         `xml:"name,attr"`
	TargetNamespace string         `xml:"targetNamespace,attr"`
	Types           []wsdlTypes    `xml:"types"`
	Messages        []wsdlMessage  `xml:"message"`
	Bindings        []wsdlBinding  `xml:"binding"`
	PortTypes       []wsdlPortType `xml:"portType"`
}

type wsdlTypes struct {
	Schemas []xsdSchema `xml:"schema"`
}

type wsdlMessage struct {
	Name  string     `xml:"name,attr"`
	Parts []wsdlPart `xml:"part"`
}

type wsdlPart struct {
	Name    string `xml:"name,attr"`
	Element string `xml:"element,attr"`
	Type    string `xml:"type,attr"`
}

type wsdlBinding struct {
	Operations []wsdlBindingOperation `xml:"operation"`
}

type wsdlBindingOperation struct {
	Name string            `xml:"name,attr"`
	SOAP wsdlSOAPOperation `xml:"operation"`
}

type wsdlSOAPOperation struct {
	SOAPAction string `xml:"soapAction,attr"`
}

type wsdlPortType struct {
	Operations []wsdlPortTypeOperation `xml:"operation"`
}

type wsdlPortTypeOperation struct {
	Name   string               `xml:"name,attr"`
	Output wsdlOperationMessage `xml:"output"`
}

type wsdlOperationMessage struct {
	Message string `xml:"message,attr"`
}

type xsdSchema struct {
	TargetNamespace string           `xml:"targetNamespace,attr"`
	Elements        []xsdElement     `xml:"element"`
	ComplexTypes    []xsdComplexType `xml:"complexType"`
}

type xsdElement struct {
	Name        string         `xml:"name,attr"`
	Ref         string         `xml:"ref,attr"`
	Type        string         `xml:"type,attr"`
	MinOccurs   string         `xml:"minOccurs,attr"`
	MaxOccurs   string         `xml:"maxOccurs,attr"`
	ComplexType xsdComplexType `xml:"complexType"`
}

type xsdComplexType struct {
	Name     string      `xml:"name,attr"`
	Sequence xsdSequence `xml:"sequence"`
	All      xsdSequence `xml:"all"`
	Choice   xsdSequence `xml:"choice"`
}

type xsdSequence struct {
	Elements []xsdElement `xml:"element"`
}
