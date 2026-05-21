package rest

import (
	"io"
	"mock/internal/application/service/engine"
	"net/http"
	"strings"

	"github.com/labstack/echo"
)

func mapEchoContext(c echo.Context) (engine.InboundRequest, error) {
	req := c.Request()

	body, err := io.ReadAll(req.Body)
	if err != nil {
		return engine.InboundRequest{}, err
	}

	soapAction := strings.Trim(req.Header.Get("SOAPAction"), `"`)
	var soapActionPtr *string
	if soapAction != "" {
		soapActionPtr = &soapAction
	}

	return engine.InboundRequest{
		Protocol:    engine.DetectProtocol(req.Header.Get(echo.HeaderContentType), soapAction, body),
		Method:      req.Method,
		Path:        req.URL.Path,
		Headers:     cloneValues(req.Header),
		Query:       cloneValues(req.URL.Query()),
		Cookies:     mapCookies(req.Cookies()),
		Body:        body,
		ContentType: req.Header.Get(echo.HeaderContentType),
		SoapAction:  soapActionPtr,
		ClientIP:    c.RealIP(),
	}, nil
}

func cloneValues(values map[string][]string) map[string][]string {
	cloned := make(map[string][]string, len(values))
	for key, value := range values {
		cloned[key] = append([]string(nil), value...)
	}

	return cloned
}

func mapCookies(cookies []*http.Cookie) map[string]string {
	mapped := make(map[string]string, len(cookies))
	for _, cookie := range cookies {
		mapped[cookie.Name] = cookie.Value
	}

	return mapped
}
