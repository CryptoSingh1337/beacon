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
	"github.com/CryptoSingh1337/beacon/server/internal/adapter/inbound/rest"
	"github.com/CryptoSingh1337/beacon/server/internal/config"
	"github.com/CryptoSingh1337/beacon/server/internal/core/service"
	"github.com/CryptoSingh1337/beacon/server/internal/logging"
)

type App struct {
	Server   *rest.Server
	Logger   *slog.Logger
	shutdown chan os.Signal
}

func LoadConfig() {
	config.Init()
}

func NewApp() *App {
	LoadConfig()
	app := &App{}
	app.Logger = logging.NewLogger(config.AppConfig.DebugMode, config.AppConfig.LogFile)
	services := service.New(service.Dependencies{
		Engine: evalengine.NewEngine(),
	})
	app.Server = rest.NewServer(services, app.Logger)
	app.shutdown = make(chan os.Signal, 1)
	signal.Notify(app.shutdown, os.Interrupt, syscall.SIGTERM)
	return app
}

func (app *App) Start() {
	go func() {
		addr := net.JoinHostPort(config.AppConfig.Addr, config.AppConfig.Port)
		app.Logger.Info("starting server", "addr", addr)
		if err := app.Server.Start(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			app.Logger.Error("server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}()
}

func (app *App) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	return app.Server.Shutdown(ctx)
}
