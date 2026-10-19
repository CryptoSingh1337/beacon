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

	auth := handlers.NewAuthHandler(services.AuthService)
	e.POST("/sign-up", versioned(versionHeader,
		map[string]echo.HandlerFunc{
			"1.0": auth.SignUp,
		},
	))
	e.POST("/sign-in", versioned(versionHeader,
		map[string]echo.HandlerFunc{
			"1.0": auth.SignIn,
		},
	))
	e.POST("/sign-in/google", versioned(versionHeader,
		map[string]echo.HandlerFunc{
			"1.0": auth.SignInWithGoogle,
		},
	))
	e.POST("/refresh-token", versioned(versionHeader,
		map[string]echo.HandlerFunc{
			"1.0": auth.RefreshToken,
		},
	))
	e.GET("/me", versioned(versionHeader,
		map[string]echo.HandlerFunc{
			"1.0": auth.CurrentUser,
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
