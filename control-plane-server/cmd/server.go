package main

import (
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/inbound/rest"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/inbound/rest/handlers"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/config"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const maxRequestBodyBytes = 1 << 20

func NewServer(cfg *config.Config, services port.Services, logger *slog.Logger) *echo.Echo {
	e := echo.New()
	e.Logger = logger
	e.HTTPErrorHandler = handlers.ErrorHandler
	e.IPExtractor = rest.ClientIpExtractor(cfg.Api.Proxy.Secret)
	if origins := cfg.Api.Cors.AllowedOrigins; len(origins) > 0 {
		e.Use(middleware.CORSWithConfig(middleware.CORSConfig{AllowOrigins: origins}))
	}
	e.Use(rest.RequestIDMiddleware(), middleware.Secure(), rest.NoStoreMiddleware)
	e.Use(rest.LoggingMiddleware(logger), middleware.Recover())
	e.Use(rest.BodyLimitMiddleware(maxRequestBodyBytes))
	oauthServer := handlers.OAuthServer{PublicUrl: cfg.Api.PublicUrl, AuthorizeUrl: cfg.Api.OAuth.AuthorizeUrl}
	e.Use(rest.AuthMiddleware(services.AuthService, cfg.Api.WhitelistedPath, oauthServer.ResourceMetadataUrl()))
	rest.RegisterRoutes(e, services, cfg.Api.VersionHeader, oauthServer)
	return e
}
