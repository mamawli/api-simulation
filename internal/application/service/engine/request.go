package engine

import (
	"strings"

	"mock/internal/domain/contract"
)

type InboundRequest struct {
	Protocol contract.ProtocolType

	Method string
	Path   string

	Headers map[string][]string
	Query   map[string][]string
	Cookies map[string]string

	Body        []byte
	ContentType string

	SoapAction *string
	ClientIP   string
}

func (r InboundRequest) BodyString() string {
	return string(r.Body)
}

func (r InboundRequest) Header(name string) string {
	values := r.Headers[name]
	if len(values) == 0 {
		return ""
	}

	return values[0]
}

func (r InboundRequest) IsSOAP() bool {
	return r.Protocol == contract.SOAP
}

func (r InboundRequest) IsREST() bool {
	return r.Protocol == contract.REST
}

func DetectProtocol(contentType string, soapAction string, body ...[]byte) contract.ProtocolType {
	contentType = strings.ToLower(contentType)

	if soapAction != "" ||
		strings.Contains(contentType, "soap") ||
		strings.Contains(contentType, "xml") {
		return contract.SOAP
	}

	if len(body) > 0 && looksLikeSOAPEnvelope(body[0]) {
		return contract.SOAP
	}

	return contract.REST
}

func looksLikeSOAPEnvelope(body []byte) bool {
	preview := string(body)
	if len(preview) > 512 {
		preview = preview[:512]
	}

	preview = strings.ToLower(preview)
	return strings.Contains(preview, ":envelope") ||
		strings.Contains(preview, "<envelope") ||
		strings.Contains(preview, "soap/envelope")
}
