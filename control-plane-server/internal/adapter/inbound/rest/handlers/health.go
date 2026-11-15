package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type HealthHandler struct {
	health port.HealthService
}

func NewHealthHandler(health port.HealthService) *HealthHandler {
	return &HealthHandler{health: health}
}

func (h *HealthHandler) Check(c *echo.Context) error {
	if err := h.health.Check(c.Request().Context()); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, "OK")
}
