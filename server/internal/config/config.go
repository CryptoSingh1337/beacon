package config

import (
	"log"
	"log/slog"
	"os"
	"strings"
)

type Config struct {
	Addr      string
	Port      string
	DebugMode bool
	LogFile   string
}

var AppConfig *Config

func Init() {
	AppConfig = &Config{
		Addr: "0.0.0.0",
		Port: "8080",
	}
	env := os.Getenv("GO_ENV")
	if env == "PROD" {
		AppConfig.LogFile = "logs/server.log"
		if env := os.Getenv("LOG_FILE"); env != "" {
			AppConfig.LogFile = env
		}
		if env := os.Getenv("SERVER_ADDR"); env != "" {
			AppConfig.Addr = env
		}
		if env := os.Getenv("SERVER_PORT"); env != "" {
			AppConfig.Port = env
		}
		if env := os.Getenv("DEBUG_MODE"); env != "" {
			AppConfig.DebugMode = env == "true"
		}
	} else {
		data, err := os.ReadFile(".env")
		if err != nil && !os.IsNotExist(err) {
			log.Fatal(err)
		}
		lines := strings.SplitSeq(string(data), "\n")
		for line := range lines {
			line = strings.TrimSpace(line)
			if len(line) == 0 || strings.HasPrefix(line, "#") {
				continue
			}
			key, value, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			switch key {
			case "SERVER_ADDR":
				AppConfig.Addr = value
			case "SERVER_PORT":
				AppConfig.Port = value
			case "DEBUG_MODE":
				AppConfig.DebugMode = value == "true"
			}
		}
	}
	validate()
	slog.Info("Configuration loaded", "config", AppConfig)
}

func validate() {
	if AppConfig.Addr == "" || AppConfig.Port == "" {
		slog.Error("Invalid configuration")
		panic("Invalid configuration")
	}
}
