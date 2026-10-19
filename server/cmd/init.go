package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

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
	Config   *config.Config
	Server   *Server
	Logger   *slog.Logger
	Pool     *pgxpool.Pool
	shutdown chan os.Signal
}

func LoadConfig() *config.Config {
	return config.Load()
}

func NewApp() *App {
	app := &App{}
	app.Config = LoadConfig()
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
	domainServices := service.New(service.Dependencies{
		EvaluationEngine:       evaluationengine.New(evalengine.NewEngine()),
		UserRepository:         postgres.NewUserRepository(app.Pool),
		UserIdentityRepository: postgres.NewUserIdentityRepository(app.Pool),
		PasswordHasher:         passwordhasher.New(),
	})
	applicationServices := application.New(application.Dependencies{
		DomainServices:   domainServices,
		Transactor:       postgres.NewTransactor(app.Pool),
		TokenIssuer:      tokens,
		IdentityVerifier: googleidentity.New(ctx, app.Config.Api.OAuth.Google.ClientId),
	})
	app.Server = NewServer(app.Config, applicationServices, tokens.ParseAccessToken, app.Logger)
	app.Server.Echo.Logger = app.Logger
	app.shutdown = make(chan os.Signal, 1)
	signal.Notify(app.shutdown, os.Interrupt, syscall.SIGTERM)
	return app
}

func (app *App) Start() {
	go func() {
		addr := net.JoinHostPort(app.Config.Api.Server.Addr, app.Config.Api.Server.Port)
		app.Logger.Info("Starting server", "addr", addr)
		if err := app.Server.Start(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			app.Logger.Error("server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}()
}

func (app *App) Stop() error {
	_, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	// TODO: cleanup
	app.Pool.Close()
	return nil
}
