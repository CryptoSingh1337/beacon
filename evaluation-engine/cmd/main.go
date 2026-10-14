package main

import (
	"evaluation-engine/internal/logger"
	"fmt"
	"os"
)

func main() {
	if err := logger.Setup(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
