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
	"github.com/CryptoSingh1337/beacon/server/internal/config"
	"github.com/CryptoSingh1337/beacon/server/internal/core/service"
	"github.com/CryptoSingh1337/beacon/server/internal/logging"
)

type App struct {
	Server   *Server
	Logger   *slog.Logger
	shutdown chan os.Signal
}

func LoadConfig() {
	config.Init()
}

func NewApp() *App {
	LoadConfig()
	app := &App{}
	app.Logger = logging.NewLogger(config.AppConfig.Api.DebugMode, config.AppConfig.Api.LogFile)
	services := service.New(service.Dependencies{
		Engine: evalengine.NewEngine(),
	})
	app.Server = NewServer(services, app.Logger)
	app.Server.Echo.Logger = app.Logger
	app.shutdown = make(chan os.Signal, 1)
	signal.Notify(app.shutdown, os.Interrupt, syscall.SIGTERM)
	return app
}

func (app *App) Start() {
	go func() {
		addr := net.JoinHostPort(config.AppConfig.Api.Server.Addr, config.AppConfig.Api.Server.Port)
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
