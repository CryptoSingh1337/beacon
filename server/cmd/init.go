package main

import (
	"context"
	"log/slog"
	"net"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"

	evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
	"github.com/CryptoSingh1337/beacon/server/internal/adapter/outbound/evaluationengine"
	"github.com/CryptoSingh1337/beacon/server/internal/adapter/outbound/googleidentity"
	"github.com/CryptoSingh1337/beacon/server/internal/adapter/outbound/passwordhasher"
	"github.com/CryptoSingh1337/beacon/server/internal/adapter/outbound/postgres"
	"github.com/CryptoSingh1337/beacon/server/internal/adapter/outbound/tokenissuer"
	"github.com/CryptoSingh1337/beacon/server/internal/application"
	"github.com/CryptoSingh1337/beacon/server/internal/config"
	"github.com/CryptoSingh1337/beacon/server/internal/core/service"
	"github.com/CryptoSingh1337/beacon/server/internal/logging"
	"github.com/CryptoSingh1337/beacon/server/internal/util"
)

type App struct {
	Config *config.Config
	Server *echo.Echo
	Logger *slog.Logger
	Pool   *pgxpool.Pool
}

func NewApp() *App {
	app := &App{}
	app.Config = config.Load()
	app.Logger = logging.NewLogger(app.Config.Api.DebugMode, app.Config.Api.LogFile)
	ctx := context.Background()
	app.Pool = util.MustFatalWithReturn(postgres.NewPool(ctx, app.Config.Database.Url))
	jwtCfg := app.Config.Api.Jwt
	tokens := tokenissuer.New(tokenissuer.Config{
		Issuer:        jwtCfg.Issuer,
		Audience:      jwtCfg.Audience,
		AccessSecret:  []byte(jwtCfg.AccessToken.Secret),
		AccessTTL:     time.Duration(jwtCfg.AccessToken.Exp) * time.Second,
		RefreshSecret: []byte(jwtCfg.RefreshToken.Secret),
		RefreshTTL:    time.Duration(jwtCfg.RefreshToken.Exp) * time.Second,
	})
	repositories := postgres.New(app.Pool)
	domainServices := service.New(service.Dependencies{
		Repositories:     repositories,
		EvaluationEngine: evaluationengine.New(evalengine.NewEngine()),
		PasswordHasher:   passwordhasher.New(),
	})
	applicationServices := application.New(application.Dependencies{
		DomainServices:   domainServices,
		Transactor:       postgres.NewTransactor(app.Pool),
		TokenIssuer:      tokens,
		IdentityVerifier: googleidentity.New(ctx, app.Config.Api.OAuth.Google.ClientId),
	})
	app.Server = NewServer(app.Config, applicationServices, app.Logger)
	return app
}

func (app *App) Run(ctx context.Context) error {
	defer app.Pool.Close()
	addr := net.JoinHostPort(app.Config.Api.Server.Addr, app.Config.Api.Server.Port)
	app.Logger.Info("Starting server", "addr", addr)
	sc := echo.StartConfig{Address: addr, HideBanner: true, HidePort: true, GracefulTimeout: 3 * time.Second}
	return sc.Start(ctx, app.Server)
}
