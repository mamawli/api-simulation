package rest

import (
	"mock/internal/application/service/engine"
	requestlogservice "mock/internal/application/service/requestlog"
	"mock/internal/domain/requestlog"
	"time"

	"github.com/labstack/echo"
)

type MockHandler struct {
	Engine      *engine.Engine
	RequestLogs *requestlogservice.Service
}

func NewMockHandler(engine *engine.Engine, requestLogs *requestlogservice.Service) *MockHandler {
	return &MockHandler{Engine: engine, RequestLogs: requestLogs}
}

func (h *MockHandler) RegisterRoutes(e *echo.Echo) {
	e.Any("/*", h.mock)
}

func (h *MockHandler) mock(c echo.Context) error {

	ictx, err := mapEchoContext(c)
	if err != nil {
		return err
	}
	result, err := h.Engine.Handle(c.Request().Context(), ictx)
	if err != nil {
		return err
	}

	delayMs := result.DelayMs
	if delayMs != 0 {
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}
	for key, value := range result.Headers {
		c.Response().Header().Set(key, value)
	}

	if err := h.RequestLogs.Save(c.Request().Context(), requestlog.Entry{
		ApiDefinitionID:    result.ApiDefinitionID,
		Method:             ictx.Method,
		Path:               ictx.Path,
		RequestHeaders:     ictx.Headers,
		RequestQuery:       ictx.Query,
		RequestBody:        ictx.BodyString(),
		ResponseStatusCode: result.StatusCode,
		ResponseHeaders:    result.Headers,
		ResponseBody:       result.Body,
	}); err != nil {
		c.Logger().Error(err)
	}

	c.Response().Header().Set(echo.HeaderContentType, result.ContentType)
	return c.Blob(result.StatusCode, result.ContentType, []byte(result.Body))
}
