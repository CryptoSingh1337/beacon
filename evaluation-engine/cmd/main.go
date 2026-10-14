package main

import (
	"fmt"
	"os"

	"github.com/CryptoSingh1337/beacon/evaluation-engine/internal/logger"
)

func main() {
	if err := logger.Setup(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
