package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/CryptoSingh1337/beacon/server/internal/api"
	apiutils "github.com/CryptoSingh1337/beacon/server/internal/api/utils"
	"github.com/CryptoSingh1337/beacon/server/internal/config"
)

type App struct {
	Api      *api.Api
	shutdown chan os.Signal
}

func LoadConfig() {
	config.Init()
}

func NewApp() *App {
	LoadConfig()
	app := &App{}
	app.Api = api.NewApi()
	app.shutdown = make(chan os.Signal, 1)
	signal.Notify(app.shutdown, os.Interrupt, syscall.SIGTERM)
	return app
}

func (app *App) Start() {
	go func() {
		addr := net.JoinHostPort(config.AppConfig.Addr, config.AppConfig.Port)
		apiutils.Logger.Info("starting server", "addr", addr)
		if err := app.Api.Server.Start(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			apiutils.Logger.Error("server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}()
}

func (app *App) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	return app.Api.Server.Shutdown(ctx)
}
