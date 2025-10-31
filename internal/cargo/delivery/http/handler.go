package http

import (
	"net/http"

	"calculate_cargo/internal/cargo/usecase"

	"github.com/labstack/echo/v4"
)

type Handler struct{ svc usecase.Service }

func NewHandler(s usecase.Service) *Handler { return &Handler{svc: s} }

func (h *Handler) Register(e *echo.Echo) {
	e.POST("/v1/cargo/weight/calc", h.Calculate)
}

func (h *Handler) Calculate(c echo.Context) error {
	var req usecase.Request
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid json"})
	}
	res, err := h.svc.Calculate(req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, res)
}
