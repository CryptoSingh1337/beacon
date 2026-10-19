package main

import (
	"context"
	"log/slog"
	"slices"

	"github.com/CryptoSingh1337/beacon/server/internal/adapter/inbound/rest"
	"github.com/CryptoSingh1337/beacon/server/internal/config"
	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v5"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/CryptoSingh1337/beacon/server/internal/core/port"
)

type Server struct {
	Echo *echo.Echo
}

func NewServer(cfg *config.Config, services port.Services, logger *slog.Logger) *Server {
	e := echo.New()
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:8080"},
	}))
	e.Use(echojwt.WithConfig(echojwt.Config{
		Skipper: func(c *echo.Context) bool {
			path := c.Request().URL.Path
			return slices.Contains(cfg.Api.WhitelistedPath, path)
		},
		SigningKey: cfg.Api.Jwt.AccessToken.Secret,
		NewClaimsFunc: func(c *echo.Context) jwt.Claims {
			return jwt.MapClaims{}
		},
	}))
	e.Use(middleware.RequestID(), middleware.Secure())
	e.Use(rest.LoggingMiddleware(logger), middleware.Recover())
	rest.RegisterRoutes(e, services, cfg.Api.VersionHeader)
	return &Server{Echo: e}
}

func (s *Server) Start(addr string) error {
	sc := echo.StartConfig{Address: addr, HideBanner: true, HidePort: true}
	return sc.Start(context.Background(), s.Echo)
}
