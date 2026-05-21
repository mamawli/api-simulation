package contract

type ProtocolType string

const (
	SOAP ProtocolType = "SOAP"
	REST ProtocolType = "Rest"
)

type ImportSource string

const (
	OpenApiSource ImportSource = "OPEN_API"
	WSDL          ImportSource = "WSDL"
	Manual        ImportSource = "MANUAL"
)

type Service struct {
	ID       string
	Protocol ProtocolType
	Name     string
	BasePath string
}

type PayloadType string

const (
	JSON PayloadType = "Json"
	XML  PayloadType = "xml"
)

type ApiDefinition struct {
	ID        string
	ServiceId string
	Name      string

	Method string
	Path   string

	SoapAction    *string
	OperationName *string

	ImportSource ImportSource
}

type ResponseTemplate struct {
	ID              string
	ApiDefinitionID string
	Name            string
	StatusCode      int
	Headers         map[string]string
	Body            string
	ContentType     string
}
