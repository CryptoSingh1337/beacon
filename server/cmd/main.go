package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	app := NewApp()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx); err != nil {
		app.Logger.Error("server stopped unexpectedly", "error", err)
		os.Exit(1)
	}
	app.Logger.Info("shutdown complete")
}
