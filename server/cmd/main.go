package main

import "os"

func main() {
	a := NewApp()
	a.Start()
	sig := <-a.shutdown
	a.Logger.Info("shutdown signal received", "signal", sig)
	if err := a.Stop(); err != nil {
		a.Logger.Error("failed to gracefully shutdown", "error", err)
		os.Exit(1)
	}
	a.Logger.Info("shutdown complete")
}
