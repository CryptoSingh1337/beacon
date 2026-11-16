package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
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
		PublicUrl       string   `mapstructure:"public_url"`
		DebugMode       bool     `mapstructure:"debug_mode"`
		LogFile         string   `mapstructure:"log_file"`
		WhitelistedPath []string `mapstructure:"whitelisted_path"`
		VersionHeader   string   `mapstructure:"version_header"`
		Cors            struct {
			AllowedOrigins []string `mapstructure:"allowed_origins"`
		} `mapstructure:"cors"`
		Proxy struct {
			Secret string `mapstructure:"secret"`
		} `mapstructure:"proxy"`
		Jwt struct {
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
			Mfa struct {
				Exp     int64    `mapstructure:"exp"`
				Secrets []string `mapstructure:"secrets"`
			} `mapstructure:"mfa"`
		} `mapstructure:"jwt"`
		Totp struct {
			EncryptionKey string `mapstructure:"encryption_key"`
		} `mapstructure:"totp"`
		OAuth struct {
			Google struct {
				ClientId string `mapstructure:"client_id"`
			} `mapstructure:"google"`
			AuthorizeUrl string `mapstructure:"authorize_url"`
		} `mapstructure:"oauth"`
	} `mapstructure:"api"`
	Database struct {
		Url                             string `mapstructure:"url"`
		MaxConns                        int32  `mapstructure:"max_conns"`
		MinConns                        int32  `mapstructure:"min_conns"`
		MaxConnLifetime                 int64  `mapstructure:"max_conn_lifetime"`
		MaxConnIdleTime                 int64  `mapstructure:"max_conn_idle_time"`
		HealthCheckPeriod               int64  `mapstructure:"health_check_period"`
		LockTimeout                     int64  `mapstructure:"lock_timeout"`
		StatementTimeout                int64  `mapstructure:"statement_timeout"`
		IdleInTransactionSessionTimeout int64  `mapstructure:"idle_in_transaction_session_timeout"`
		TransactionTimeout              int64  `mapstructure:"transaction_timeout"`
	} `mapstructure:"database"`
	Engine struct {
		MaxCompiledRules int `mapstructure:"max_compiled_rules"`
	} `mapstructure:"engine"`
	Mail struct {
		Provider string `mapstructure:"provider"`
		From     string `mapstructure:"from"`
		Resend   struct {
			ApiKey string `mapstructure:"api_key"`
		} `mapstructure:"resend"`
		Smtp struct {
			Host     string `mapstructure:"host"`
			Port     string `mapstructure:"port"`
			Username string `mapstructure:"username"`
			Password string `mapstructure:"password"`
		} `mapstructure:"smtp"`
		VerifyUrl                       string `mapstructure:"verify_url"`
		ResetPasswordUrl                string `mapstructure:"reset_password_url"`
		ForgotPasswordUrl               string `mapstructure:"forgot_password_url"`
		AcceptInvitationUrl             string `mapstructure:"accept_invitation_url"`
		AcceptOrganizationInvitationUrl string `mapstructure:"accept_organization_invitation_url"`
	} `mapstructure:"mail"`
	Distribution struct {
		Enabled     bool   `mapstructure:"enabled"`
		ApiUrl      string `mapstructure:"api_url"`
		ApiKey      string `mapstructure:"api_key"`
		TokenSecret string `mapstructure:"token_secret"`
		TokenExp    int64  `mapstructure:"token_exp"`
	} `mapstructure:"distribution"`
}

const (
	MailProviderResend = "resend"
	MailProviderSmtp   = "smtp"
)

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
		slog.Info("Configuration loaded", "config", redacted(*cfg))
	}
	util.MustFatal(validate(cfg))
	return cfg
}

func validate(cfg *Config) error {
	jwt := cfg.Api.Jwt
	mail := cfg.Mail
	distribution := cfg.Distribution
	required := []struct {
		key   string
		valid bool
	}{
		{"api.server.addr", cfg.Api.Server.Addr != ""},
		{"api.server.port", cfg.Api.Server.Port != ""},
		{"api.public_url", cfg.Api.PublicUrl != ""},
		{"api.oauth.authorize_url", cfg.Api.OAuth.AuthorizeUrl != ""},
		{"database.url", cfg.Database.Url != ""},
		{"api.jwt.audience", jwt.Audience != ""},
		{"api.jwt.access_token.secrets", validSecrets(jwt.AccessToken.Secrets)},
		{"api.jwt.refresh_token.secrets", validSecrets(jwt.RefreshToken.Secrets)},
		{"api.jwt.email_verification.secrets", validSecrets(jwt.EmailVerification.Secrets)},
		{"api.jwt.password_reset.secrets", validSecrets(jwt.PasswordReset.Secrets)},
		{"api.jwt.mfa.secrets", validSecrets(jwt.Mfa.Secrets)},
		{"api.totp.encryption_key", cfg.Api.Totp.EncryptionKey != ""},
		{"mail.provider", mail.Provider != ""},
		{"mail.smtp.host", mail.Provider != MailProviderSmtp || mail.Smtp.Host != ""},
		{"mail.smtp.port", mail.Provider != MailProviderSmtp || mail.Smtp.Port != ""},
		{"mail.from", mail.From != ""},
		{"mail.verify_url", mail.VerifyUrl != ""},
		{"mail.reset_password_url", mail.ResetPasswordUrl != ""},
		{"mail.forgot_password_url", mail.ForgotPasswordUrl != ""},
		{"mail.accept_invitation_url", mail.AcceptInvitationUrl != ""},
		{"mail.accept_organization_invitation_url", mail.AcceptOrganizationInvitationUrl != ""},
		{"distribution.api_url", !distribution.Enabled || distribution.ApiUrl != ""},
		{"distribution.api_key", !distribution.Enabled || distribution.ApiKey != ""},
		{"distribution.token_secret", !distribution.Enabled || distribution.TokenSecret != ""},
	}
	var missing []string
	for _, r := range required {
		if !r.valid {
			missing = append(missing, r.key+" ("+envKey(r.key)+")")
		}
	}
	if len(missing) > 0 {
		return errors.New("invalid configuration: missing or empty " + strings.Join(missing, ", "))
	}
	if mail.Provider != MailProviderResend && mail.Provider != MailProviderSmtp {
		return fmt.Errorf("invalid configuration: mail.provider (MAIL_PROVIDER) is %q, which isn't %s or %s",
			mail.Provider, MailProviderResend, MailProviderSmtp)
	}
	secrets := []configSecrets{
		{"api.jwt.access_token.secrets", jwt.AccessToken.Secrets},
		{"api.jwt.refresh_token.secrets", jwt.RefreshToken.Secrets},
		{"api.jwt.email_verification.secrets", jwt.EmailVerification.Secrets},
		{"api.jwt.password_reset.secrets", jwt.PasswordReset.Secrets},
		{"api.jwt.mfa.secrets", jwt.Mfa.Secrets},
	}
	if distribution.Enabled {
		secrets = append(secrets, configSecrets{"distribution.token_secret", []string{distribution.TokenSecret}})
	}
	for _, s := range secrets {
		for i, secret := range s.values {
			if len(secret) < minJwtSecretBytes {
				return fmt.Errorf("invalid configuration: %s (%s) item %d is %d bytes, but every secret must be at least %d",
					s.key, envKey(s.key), i+1, len(secret), minJwtSecretBytes)
			}
		}
	}
	if !isLoopback(cfg.Api.Server.Addr) {
		shared := slices.Concat(secrets, []configSecrets{
			{"api.totp.encryption_key", []string{cfg.Api.Totp.EncryptionKey}},
			{"api.proxy.secret", []string{cfg.Api.Proxy.Secret}},
		})
		if distribution.Enabled {
			shared = append(shared, configSecrets{"distribution.api_key", []string{distribution.ApiKey}})
		}
		for _, s := range shared {
			if slices.ContainsFunc(s.values, isDevSecret) {
				return fmt.Errorf("invalid configuration: %s (%s) holds a secret from config-dev.yaml, which is public, "+
					"while api.server.addr (API_SERVER_ADDR) is %q; set your own secret or listen on localhost",
					s.key, envKey(s.key), cfg.Api.Server.Addr)
			}
		}
	}
	if distribution.Enabled && distribution.TokenExp < 60 {
		return fmt.Errorf("invalid configuration: distribution.token_exp (DISTRIBUTION_TOKEN_EXP) is %d, "+
			"but must be at least 60 seconds", distribution.TokenExp)
	}
	if cfg.Engine.MaxCompiledRules < 1 {
		return fmt.Errorf("invalid configuration: engine.max_compiled_rules (ENGINE_MAX_COMPILED_RULES) is %d, "+
			"but must be at least 1", cfg.Engine.MaxCompiledRules)
	}
	for _, origin := range cfg.Api.Cors.AllowedOrigins {
		if !isOrigin(origin) {
			return fmt.Errorf("invalid configuration: api.cors.allowed_origins (API_CORS_ALLOWED_ORIGINS) holds %q, "+
				"which isn't an origin such as https://app.example.com", origin)
		}
	}
	if !isOrigin(cfg.Api.PublicUrl) {
		return fmt.Errorf("invalid configuration: api.public_url (API_PUBLIC_URL) is %q, "+
			"which isn't an origin such as https://api.example.com", cfg.Api.PublicUrl)
	}
	return nil
}

func isOrigin(origin string) bool {
	u, err := url.Parse(origin)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.Scheme+"://"+u.Host == origin
}

const minJwtSecretBytes = 32

type configSecrets struct {
	key    string
	values []string
}

var devSecrets = []string{
	"dev-access-token-secret-not-for-production",
	"dev-refresh-token-secret-not-for-production",
	"dev-email-verification-secret-not-for-production",
	"dev-password-reset-secret-not-for-production",
	"dev-mfa-secret-not-for-production",
	"ZGV2LXRvdHAtZW5jcnlwdGlvbi1rZXktMzItYnl0ZXM=",
	"api-proxy-secret",
	"local-dev-api-key",
	"replace-with-a-long-random-local-secret",
}

func isDevSecret(secret string) bool {
	return slices.Contains(devSecrets, secret)
}

func isLoopback(addr string) bool {
	if addr == "localhost" {
		return true
	}
	ip := net.ParseIP(addr)
	return ip != nil && ip.IsLoopback()
}

func envKey(key string) string {
	return strings.ToUpper(strings.ReplaceAll(key, ".", "_"))
}

const redactedSecret = "xxxxx"

func redacted(cfg Config) Config {
	jwt := &cfg.Api.Jwt
	jwt.AccessToken.Secrets = redactAll(jwt.AccessToken.Secrets)
	jwt.RefreshToken.Secrets = redactAll(jwt.RefreshToken.Secrets)
	jwt.EmailVerification.Secrets = redactAll(jwt.EmailVerification.Secrets)
	jwt.PasswordReset.Secrets = redactAll(jwt.PasswordReset.Secrets)
	jwt.Mfa.Secrets = redactAll(jwt.Mfa.Secrets)
	cfg.Api.Totp.EncryptionKey = redact(cfg.Api.Totp.EncryptionKey)
	cfg.Api.Proxy.Secret = redact(cfg.Api.Proxy.Secret)
	cfg.Mail.Resend.ApiKey = redact(cfg.Mail.Resend.ApiKey)
	cfg.Mail.Smtp.Password = redact(cfg.Mail.Smtp.Password)
	cfg.Distribution.ApiKey = redact(cfg.Distribution.ApiKey)
	cfg.Distribution.TokenSecret = redact(cfg.Distribution.TokenSecret)
	cfg.Database.Url = redactDatabaseUrl(cfg.Database.Url)
	return cfg
}

func redactAll(secrets []string) []string {
	redacted := make([]string, len(secrets))
	for i, secret := range secrets {
		redacted[i] = redact(secret)
	}
	return redacted
}

func redact(secret string) string {
	if secret == "" {
		return ""
	}
	return redactedSecret
}

func redactDatabaseUrl(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" {
		return redact(raw)
	}
	query := u.Query()
	for key := range query {
		if strings.Contains(key, "password") {
			query.Set(key, redactedSecret)
		}
	}
	u.RawQuery = query.Encode()
	return u.Redacted()
}

func validSecrets(secrets []string) bool {
	return len(secrets) > 0 && !slices.Contains(secrets, "")
}
