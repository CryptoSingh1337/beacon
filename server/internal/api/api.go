package api

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	apiutils "github.com/CryptoSingh1337/beacon/server/internal/api/utils"
	"github.com/CryptoSingh1337/beacon/server/internal/config"
)

type Api struct {
	Server *echo.Echo
}

func NewApi() *Api {
	api := &Api{}
	apiutils.NewLogger(config.AppConfig.DebugMode, config.AppConfig.LogFile)
	e := initHttpServer()
	e.HideBanner = true
	e.HidePort = true
	api.Server = e

	e.GET("/healthz", func(c echo.Context) error {
		return c.JSON(http.StatusOK, nil)
	})
	e.POST("/evaluate", evaluate)
	return api
}

func initHttpServer() *echo.Echo {
	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(apiutils.LoggingMiddleware)
	return e
}
