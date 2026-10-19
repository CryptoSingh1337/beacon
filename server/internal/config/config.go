package config

import (
	"log/slog"
	"os"
	"strings"

	"github.com/CryptoSingh1337/beacon/server/internal/util"
	"github.com/spf13/viper"
)

type Config struct {
	Api struct {
		Server struct {
			Addr string `mapstructure:"addr"`
			Port string `mapstructure:"port"`
		} `mapstructure:"server"`
		DebugMode       bool     `mapstructure:"debug_mode"`
		LogFile         string   `mapstructure:"log_file"`
		WhitelistedPath []string `mapstructure:"whitelisted_path"`
		VersionHeader   string   `mapstructure:"version_header"`
		Jwt             struct {
			Audience    string `mapstructure:"audience"`
			Issuer      string `mapstructure:"issuer"`
			AccessToken struct {
				Exp    int64  `mapstructure:"exp"`
				Secret string `mapstructure:"secret"`
			} `mapstructure:"access_token"`
			RefreshToken struct {
				Exp    int64  `mapstructure:"exp"`
				Secret string `mapstructure:"secret"`
			} `mapstructure:"refresh_token"`
		} `mapstructure:"jwt"`
		OAuth struct {
			Google struct {
				ClientId string `mapstructure:"client_id"`
			} `mapstructure:"google"`
		} `mapstructure:"oauth"`
	} `mapstructure:"api"`
	Database struct {
		Url string `mapstructure:"url"`
	} `mapstructure:"database"`
}

func Load() *Config {
	viperCfg := viper.New()
	cfg := &Config{}
	env := os.Getenv("GO_ENV")
	configName := "config-" + env
	viperCfg.SetConfigName(configName)
	viperCfg.SetConfigType("yaml")
	viperCfg.AddConfigPath(".")
	viperCfg.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viperCfg.AutomaticEnv()
	err := viperCfg.ReadInConfig()
	if err != nil {
		util.MustFatal(err)
	}
	err = viperCfg.Unmarshal(cfg)
	if err != nil {
		util.MustFatal(err)
	}
	if env != "PROD" {
		slog.Info("Configuration loaded", "config", cfg)
	}
	validate(cfg)
	return cfg
}

func validate(cfg *Config) {
	if cfg.Api.Server.Addr == "" || cfg.Api.Server.Port == "" {
		slog.Error("Invalid configuration")
		os.Exit(1)
	}
	if cfg.Database.Url == "" || cfg.Api.Jwt.AccessToken.Secret == "" || cfg.Api.Jwt.RefreshToken.Secret == "" {
		slog.Error("Invalid configuration: database url and jwt secrets are required")
		os.Exit(1)
	}
}
