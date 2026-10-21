package rest

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane/internal/adapter/inbound/rest/handlers"
	"github.com/CryptoSingh1337/beacon/control-plane/internal/core/port"
)

const authRequestsPerMinute = 10

func RegisterRoutes(e *echo.Echo, services port.Services, versionHeader string) {
	v1 := func(handler echo.HandlerFunc) echo.HandlerFunc {
		return versioned(versionHeader, map[string]echo.HandlerFunc{"1.0": handler})
	}

	e.GET("/healthz", handlers.Health)

	evaluator := handlers.NewEvaluatorHandler(services.EvaluatorService)
	e.POST("/evaluate", v1(evaluator.Evaluate))

	authLimit := RateLimitMiddleware(authRequestsPerMinute)
	auth := handlers.NewAuthHandler(services.AuthService)
	e.POST("/sign-up", v1(auth.SignUp), authLimit)
	e.POST("/sign-in", v1(auth.SignIn), authLimit)
	e.POST("/sign-in/google", v1(auth.SignInWithGoogle))
	e.POST("/refresh-token", v1(auth.RefreshToken))
	e.POST("/verify-email", v1(auth.VerifyEmail))
	e.POST("/forgot-password", v1(auth.ForgotPassword), authLimit)
	e.POST("/reset-password", v1(auth.ResetPassword))
	e.POST("/change-password", v1(auth.ChangePassword))
	e.POST("/sign-out-all", v1(auth.SignOutAll))
	e.GET("/me", v1(auth.CurrentUser))
}

func versioned(header string, byVersion map[string]echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		handler, ok := byVersion[c.Request().Header.Get(header)]
		if !ok {
			return echo.NewHTTPError(http.StatusBadRequest, "Unsupported API version")
		}
		return handler(c)
	}
}
