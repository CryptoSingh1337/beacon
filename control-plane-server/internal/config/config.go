package config

import (
	"errors"
	"log/slog"
	"os"
	"slices"
	"strings"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/util"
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
				Exp     int64    `mapstructure:"exp"`
				Secrets []string `mapstructure:"secrets"`
			} `mapstructure:"access_token"`
			RefreshToken struct {
				Exp     int64    `mapstructure:"exp"`
				Secrets []string `mapstructure:"secrets"`
			} `mapstructure:"refresh_token"`
			EmailVerification struct {
				Exp     int64    `mapstructure:"exp"`
				Secrets []string `mapstructure:"secrets"`
			} `mapstructure:"email_verification"`
			PasswordReset struct {
				Exp     int64    `mapstructure:"exp"`
				Secrets []string `mapstructure:"secrets"`
			} `mapstructure:"password_reset"`
		} `mapstructure:"jwt"`
		OAuth struct {
			Google struct {
				ClientId string `mapstructure:"client_id"`
			} `mapstructure:"google"`
		} `mapstructure:"oauth"`
	} `mapstructure:"api"`
	Database struct {
		Url               string `mapstructure:"url"`
		MaxConns          int32  `mapstructure:"max_conns"`
		MinConns          int32  `mapstructure:"min_conns"`
		MaxConnLifetime   int64  `mapstructure:"max_conn_lifetime"`
		MaxConnIdleTime   int64  `mapstructure:"max_conn_idle_time"`
		HealthCheckPeriod int64  `mapstructure:"health_check_period"`
	} `mapstructure:"database"`
	Mail struct {
		Host              string `mapstructure:"host"`
		Port              string `mapstructure:"port"`
		Username          string `mapstructure:"username"`
		Password          string `mapstructure:"password"`
		From              string `mapstructure:"from"`
		VerifyUrl         string `mapstructure:"verify_url"`
		ResetPasswordUrl  string `mapstructure:"reset_password_url"`
		ForgotPasswordUrl string `mapstructure:"forgot_password_url"`
	} `mapstructure:"mail"`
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
	util.MustFatal(viperCfg.ReadInConfig())
	util.MustFatal(viperCfg.Unmarshal(cfg))
	if env != "prod" {
		slog.Info("Configuration loaded", "config", cfg)
	}
	util.MustFatal(validate(cfg))
	return cfg
}

func validate(cfg *Config) error {
	jwt := cfg.Api.Jwt
	if cfg.Api.Server.Addr == "" || cfg.Api.Server.Port == "" || cfg.Database.Url == "" || jwt.Audience == "" ||
		!validSecrets(jwt.AccessToken.Secrets) || !validSecrets(jwt.RefreshToken.Secrets) ||
		!validSecrets(jwt.EmailVerification.Secrets) || !validSecrets(jwt.PasswordReset.Secrets) ||
		cfg.Mail.Host == "" || cfg.Mail.Port == "" || cfg.Mail.From == "" || cfg.Mail.VerifyUrl == "" ||
		cfg.Mail.ResetPasswordUrl == "" || cfg.Mail.ForgotPasswordUrl == "" {
		return errors.New("invalid configuration: server addr and port, database url, jwt audience, non-empty jwt " +
			"secrets and mail host, port, from, verify_url, reset_password_url and forgot_password_url are required")
	}
	return nil
}

func validSecrets(secrets []string) bool {
	return len(secrets) > 0 && !slices.Contains(secrets, "")
}
