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

	evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
	"github.com/CryptoSingh1337/beacon/server/internal/adapter/outbound/evaluationengine"
	"github.com/CryptoSingh1337/beacon/server/internal/application"
	"github.com/CryptoSingh1337/beacon/server/internal/config"
	"github.com/CryptoSingh1337/beacon/server/internal/core/service"
	"github.com/CryptoSingh1337/beacon/server/internal/logging"
)

type App struct {
	Config   *config.Config
	Server   *Server
	Logger   *slog.Logger
	shutdown chan os.Signal
}

func LoadConfig() *config.Config {
	return config.Load()
}

func NewApp() *App {
	app := &App{}
	app.Config = LoadConfig()
	app.Logger = logging.NewLogger(app.Config.Api.DebugMode, app.Config.Api.LogFile)
	domainServices := service.New(service.Dependencies{
		EvaluationEngine: evaluationengine.New(evalengine.NewEngine()),
	})
	applicationServices := application.New(application.Dependencies{
		DomainServices: domainServices,
	})
	app.Server = NewServer(app.Config, applicationServices, app.Logger)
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
	return nil
}
