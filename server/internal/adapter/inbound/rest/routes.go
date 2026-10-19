package rest

import (
	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/server/internal/adapter/inbound/rest/handlers"
	"github.com/CryptoSingh1337/beacon/server/internal/core/port"
)

func RegisterRoutes(e *echo.Echo, services port.Services) {
	e.GET("/healthz", handlers.Health)

	evaluator := handlers.NewEvaluatorHandler(services.Evaluator)
	e.POST("/evaluate", evaluator.Evaluate)
}
