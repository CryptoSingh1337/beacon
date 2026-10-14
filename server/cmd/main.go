package main

import (
	"os"

	apiutils "github.com/CryptoSingh1337/beacon/server/internal/api/utils"
)

func main() {
	a := NewApp()
	a.Start()
	sig := <-a.shutdown
	apiutils.Logger.Info("shutdown signal received", "signal", sig)
	if err := a.Stop(); err != nil {
		apiutils.Logger.Error("failed to gracefully shutdown", "error", err)
		os.Exit(1)
	}
	apiutils.Logger.Info("shutdown complete")
}
