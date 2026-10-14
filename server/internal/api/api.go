package api

import (
	"net/http"

	evaluationengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/CryptoSingh1337/beacon/server/internal/api/handler"
	apiutils "github.com/CryptoSingh1337/beacon/server/internal/api/utils"
	"github.com/CryptoSingh1337/beacon/server/internal/config"
)

type Api struct {
	Server           *echo.Echo
	EvaluationEngine *evaluationengine.EvaluationEngine
}

func NewApi() *Api {
	api := &Api{}
	apiutils.NewLogger(config.AppConfig.DebugMode, config.AppConfig.LogFile)
	e := initHttpServer()
	e.HideBanner = true
	e.HidePort = true
	api.Server = e
	api.EvaluationEngine = evaluationengine.NewEngine()

	e.GET("/healthz", func(c echo.Context) error {
		return c.JSON(http.StatusOK, nil)
	})
	h := handler.NewEvaluatorHandler(api.EvaluationEngine)
	e.POST("/evaluate", h.Evaluate)
	return api
}

func initHttpServer() *echo.Echo {
	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(apiutils.LoggingMiddleware)
	return e
}
