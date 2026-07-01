package http

import (
	"strconv"

	"github.com/labstack/echo/v4"

	"go-backend-template/internal/modules/example/application"
	"go-backend-template/internal/shared/response"
)

type Handler struct {
	service *application.Service
}

func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(group *echo.Group) {
	group.POST("/examples", h.Create)
	group.GET("/examples/:id", h.GetByID)
	group.GET("/examples", h.List)
}

func (h *Handler) Create(c echo.Context) error {
	var req application.CreateExampleRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	result, err := h.service.Create(c.Request().Context(), req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, "example created", result)
}

func (h *Handler) GetByID(c echo.Context) error {
	result, err := h.service.GetByID(c.Request().Context(), c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, "success", result)
}

func (h *Handler) List(c echo.Context) error {
	req := application.ListExamplesRequest{
		Page:    queryInt(c, "page"),
		PerPage: queryInt(c, "per_page"),
	}

	result, err := h.service.List(c.Request().Context(), req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, "success", result)
}

func queryInt(c echo.Context, name string) int {
	value := c.QueryParam(name)
	if value == "" {
		return 0
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}

	return parsed
}
