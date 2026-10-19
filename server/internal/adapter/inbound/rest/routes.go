package rest

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/server/internal/adapter/inbound/rest/handlers"
	"github.com/CryptoSingh1337/beacon/server/internal/core/port"
)

func RegisterRoutes(e *echo.Echo, services port.Services, versionHeader string) {
	e.GET("/healthz", handlers.Health)

	evaluator := handlers.NewEvaluatorHandler(services.EvaluatorService)
	e.POST("/evaluate", versioned(versionHeader,
		map[string]echo.HandlerFunc{
			"1.0": evaluator.Evaluate,
		},
	))
}

func versioned(header string, _handlers map[string]echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		v := c.Request().Header.Get(header)
		handler, ok := _handlers[v]
		if !ok {
			return handlers.ErrorResponse(c, http.StatusBadRequest, "Unsupported API version")
		}
		return handler(c)
	}
}
