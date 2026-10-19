package config

import (
	"log/slog"
	"os"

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
	} `mapstructure:"api"`
}

var AppConfig *Config

func Init() {
	viperCfg := viper.New()
	AppConfig = &Config{}
	env := os.Getenv("GO_ENV")
	configName := "config-" + env
	viperCfg.SetConfigName(configName)
	viperCfg.SetConfigType("yaml")
	viperCfg.AddConfigPath(".")
	viperCfg.AutomaticEnv()
	err := viperCfg.ReadInConfig()
	if err != nil {
		util.MustFatal(err)
	}
	err = viperCfg.Unmarshal(&AppConfig)
	if env != "PROD" {
		slog.Info("Configuration loaded", "config", AppConfig)
	}
	validate()
}

func validate() {
	if AppConfig.Api.Server.Addr == "" || AppConfig.Api.Server.Port == "" {
		slog.Error("Invalid configuration")
		os.Exit(1)
	}
}
