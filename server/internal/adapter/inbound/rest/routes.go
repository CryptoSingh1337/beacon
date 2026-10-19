package rest

import (
	"net/http"

	"github.com/CryptoSingh1337/beacon/server/internal/config"
	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/server/internal/adapter/inbound/rest/handlers"
	"github.com/CryptoSingh1337/beacon/server/internal/core/port"
)

func RegisterRoutes(e *echo.Echo, services port.Services) {
	e.GET("/healthz", handlers.Health)

	evaluator := handlers.NewEvaluatorHandler(services.Evaluator)
	e.POST("/evaluate", versioned(
		map[string]echo.HandlerFunc{
			"1.0": evaluator.Evaluate,
		},
	))
}

func versioned(_handlers map[string]echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		v := c.Request().Header.Get(config.AppConfig.Api.VersionHeader)
		handler, ok := _handlers[v]
		if !ok {
			return handlers.ErrorResponse(c, http.StatusBadRequest, "Unsupported API version")
		}
		return handler(c)
	}
}
