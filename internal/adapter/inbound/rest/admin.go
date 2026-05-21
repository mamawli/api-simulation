package rest

import (
	"encoding/json"
	"io"
	"mock/internal/application/service/management"
	requestlogservice "mock/internal/application/service/requestlog"
	"net/http"
	"strings"

	"github.com/labstack/echo"
)

type AdminHandler struct {
	management  *management.Service
	requestLogs *requestlogservice.Service
}

func NewAdminHandler(management *management.Service, requestLogs *requestlogservice.Service) *AdminHandler {
	return &AdminHandler{management: management, requestLogs: requestLogs}
}

func (h *AdminHandler) RegisterRoutes(e *echo.Echo) {
	group := e.Group("/admin")

	group.GET("/services", h.listServices)
	group.POST("/services", h.createService)
	group.PUT("/services/:id", h.updateService)
	group.GET("/apis", h.listAPIs)
	group.POST("/apis", h.createAPI)
	group.PUT("/apis/:id", h.updateAPI)
	group.GET("/responses", h.listResponses)
	group.POST("/responses", h.createResponse)
	group.PUT("/responses/:id", h.updateResponse)
	group.GET("/rules", h.listRules)
	group.POST("/rules", h.createRule)
	group.PUT("/rules/:id", h.updateRule)
	group.GET("/conditions", h.listConditions)
	group.POST("/conditions", h.createCondition)
	group.PUT("/conditions/:id", h.updateCondition)
	group.GET("/delays", h.listDelays)
	group.POST("/delays", h.createDelay)
	group.PUT("/delays/:id", h.updateDelay)
	group.GET("/request-logs", h.listRequestLogs)
	group.POST("/imports/openapi", h.importOpenAPI)
	group.POST("/imports/wsdl", h.importWSDL)
}

func (h *AdminHandler) listServices(c echo.Context) error {
	result, err := h.management.ListServices(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) createService(c echo.Context) error {
	var req management.CreateServiceRequest
	if err := bindJSON(c, &req); err != nil {
		return badRequest(c, err)
	}

	result, err := h.management.CreateService(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (h *AdminHandler) updateService(c echo.Context) error {
	var req management.CreateServiceRequest
	if err := bindJSON(c, &req); err != nil {
		return badRequest(c, err)
	}
	req.ID = c.Param("id")

	result, err := h.management.CreateService(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) listAPIs(c echo.Context) error {
	result, err := h.management.ListAPIs(c.Request().Context(), c.QueryParam("serviceId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) createAPI(c echo.Context) error {
	var req management.CreateAPIRequest
	if err := bindJSON(c, &req); err != nil {
		return badRequest(c, err)
	}

	result, err := h.management.CreateAPI(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (h *AdminHandler) updateAPI(c echo.Context) error {
	var req management.CreateAPIRequest
	if err := bindJSON(c, &req); err != nil {
		return badRequest(c, err)
	}
	req.ID = c.Param("id")

	result, err := h.management.CreateAPI(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) listResponses(c echo.Context) error {
	result, err := h.management.ListResponses(c.Request().Context(), c.QueryParam("apiDefinitionId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) createResponse(c echo.Context) error {
	var req management.CreateResponseRequest
	if err := bindJSON(c, &req); err != nil {
		return badRequest(c, err)
	}

	result, err := h.management.CreateResponse(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (h *AdminHandler) updateResponse(c echo.Context) error {
	var req management.CreateResponseRequest
	if err := bindJSON(c, &req); err != nil {
		return badRequest(c, err)
	}
	req.ID = c.Param("id")

	result, err := h.management.CreateResponse(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) listRules(c echo.Context) error {
	result, err := h.management.ListRules(c.Request().Context(), c.QueryParam("apiDefinitionId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) createRule(c echo.Context) error {
	var req management.CreateRuleRequest
	if err := bindJSON(c, &req); err != nil {
		return badRequest(c, err)
	}

	result, err := h.management.CreateRule(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (h *AdminHandler) updateRule(c echo.Context) error {
	var req management.CreateRuleRequest
	if err := bindJSON(c, &req); err != nil {
		return badRequest(c, err)
	}
	req.ID = c.Param("id")

	result, err := h.management.CreateRule(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) listConditions(c echo.Context) error {
	result, err := h.management.ListConditions(c.Request().Context(), c.QueryParam("ruleId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) createCondition(c echo.Context) error {
	var req management.CreateConditionRequest
	if err := bindJSON(c, &req); err != nil {
		return badRequest(c, err)
	}

	result, err := h.management.CreateCondition(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (h *AdminHandler) updateCondition(c echo.Context) error {
	var req management.CreateConditionRequest
	if err := bindJSON(c, &req); err != nil {
		return badRequest(c, err)
	}
	req.ID = c.Param("id")

	result, err := h.management.CreateCondition(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) listDelays(c echo.Context) error {
	result, err := h.management.ListDelays(c.Request().Context(), c.QueryParam("responseId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) listRequestLogs(c echo.Context) error {
	result, err := h.requestLogs.List(c.Request().Context(), c.QueryParam("apiDefinitionId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) createDelay(c echo.Context) error {
	var req management.CreateDelayRequest
	if err := bindJSON(c, &req); err != nil {
		return badRequest(c, err)
	}

	result, err := h.management.CreateDelay(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (h *AdminHandler) updateDelay(c echo.Context) error {
	var req management.CreateDelayRequest
	if err := bindJSON(c, &req); err != nil {
		return badRequest(c, err)
	}
	req.ID = c.Param("id")

	result, err := h.management.CreateDelay(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) importOpenAPI(c echo.Context) error {
	var req management.ImportOpenAPIRequest
	if err := bindOpenAPIImport(c, &req); err != nil {
		return badRequest(c, err)
	}

	result, err := h.management.ImportOpenAPI(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (h *AdminHandler) importWSDL(c echo.Context) error {
	var req management.ImportWSDLRequest
	if err := bindWSDLImport(c, &req); err != nil {
		return badRequest(c, err)
	}

	result, err := h.management.ImportWSDL(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func bindJSON(c echo.Context, target any) error {
	return json.NewDecoder(c.Request().Body).Decode(target)
}

func bindOpenAPIImport(c echo.Context, target *management.ImportOpenAPIRequest) error {
	if !isMultipart(c) {
		return bindJSON(c, target)
	}

	document, err := readUploadedFile(c)
	if err != nil {
		return err
	}

	target.ServiceID = c.FormValue("serviceId")
	target.Name = c.FormValue("name")
	target.BasePath = c.FormValue("basePath")
	target.Document = document
	return nil
}

func bindWSDLImport(c echo.Context, target *management.ImportWSDLRequest) error {
	if !isMultipart(c) {
		return bindJSON(c, target)
	}

	document, err := readUploadedFile(c)
	if err != nil {
		return err
	}

	target.ServiceID = c.FormValue("serviceId")
	target.Name = c.FormValue("name")
	target.BasePath = c.FormValue("basePath")
	target.Document = string(document)
	return nil
}

func readUploadedFile(c echo.Context) ([]byte, error) {
	file, err := c.FormFile("file")
	if err != nil {
		return nil, err
	}

	opened, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer opened.Close()

	return io.ReadAll(opened)
}

func isMultipart(c echo.Context) bool {
	return strings.HasPrefix(c.Request().Header.Get(echo.HeaderContentType), "multipart/form-data")
}

func badRequest(c echo.Context, err error) error {
	return c.JSON(http.StatusBadRequest, map[string]string{
		"error": err.Error(),
	})
}
