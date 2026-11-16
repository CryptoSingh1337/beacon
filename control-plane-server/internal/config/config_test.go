package config

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestValidate_AllowedOrigins(t *testing.T) {
	tests := []struct {
		name    string
		origins []string
		wantErr string
	}{
		{"none", nil, ""},
		{"https origin", []string{"https://app.example.com"}, ""},
		{"origins with ports", []string{"http://localhost:3000", "https://app.example.com:8443"}, ""},
		{"trailing slash", []string{"https://app.example.com/"}, `"https://app.example.com/"`},
		{"path", []string{"https://app.example.com/app"}, `"https://app.example.com/app"`},
		{"wildcard", []string{"*"}, `"*"`},
		{"no scheme", []string{"app.example.com"}, `"app.example.com"`},
		{"other scheme", []string{"ftp://app.example.com"}, `"ftp://app.example.com"`},
		{"one bad among good", []string{"https://app.example.com", ""}, `""`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.Api.Cors.AllowedOrigins = tt.origins
			err := validate(cfg)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "api.cors.allowed_origins") || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want one naming api.cors.allowed_origins and %s", err, tt.wantErr)
			}
		})
	}
}

func TestValidate_RequiresOAuthUrls(t *testing.T) {
	cfg := validConfig()
	cfg.Api.PublicUrl = ""
	cfg.Api.OAuth.AuthorizeUrl = ""
	err := validate(cfg)
	for _, want := range []string{"api.public_url (API_PUBLIC_URL)", "api.oauth.authorize_url (API_OAUTH_AUTHORIZE_URL)"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("error = %v, want one naming %s", err, want)
		}
	}
}

func TestValidate_PublicUrl(t *testing.T) {
	tests := []struct {
		url   string
		valid bool
	}{
		{"https://api.example.com", true},
		{"http://localhost:8080", true},
		{"https://api.example.com/", false},
		{"https://api.example.com/mcp", false},
		{"api.example.com", false},
		{"ftp://api.example.com", false},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			cfg := validConfig()
			cfg.Api.PublicUrl = tt.url
			err := validate(cfg)
			if tt.valid != (err == nil) {
				t.Fatalf("validate(%q) = %v, want valid %v", tt.url, err, tt.valid)
			}
			if err != nil && !strings.Contains(err.Error(), "api.public_url (API_PUBLIC_URL)") {
				t.Fatalf("error = %v, want one naming api.public_url", err)
			}
		})
	}
}

func TestValidate_MailProvider(t *testing.T) {
	tests := []struct {
		name     string
		provider string
		smtpHost string
		smtpPort string
		wantErr  []string
	}{
		{"resend needs no SMTP server", MailProviderResend, "", "", nil},
		{"smtp with a server", MailProviderSmtp, "localhost", "587", nil},
		{"smtp without a server", MailProviderSmtp, "", "", []string{"mail.smtp.host (MAIL_SMTP_HOST)", "mail.smtp.port (MAIL_SMTP_PORT)"}},
		{"no provider", "", "", "", []string{"mail.provider (MAIL_PROVIDER)"}},
		{"unknown provider", "sendgrid", "", "", []string{`mail.provider (MAIL_PROVIDER) is "sendgrid", which isn't resend or smtp`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.Mail.Provider = tt.provider
			cfg.Mail.Smtp.Host = tt.smtpHost
			cfg.Mail.Smtp.Port = tt.smtpPort
			err := validate(cfg)
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			for _, want := range tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Fatalf("error = %v, want one holding %s", err, want)
				}
			}
		})
	}
}

func TestValidate_RequiresTotpKeys(t *testing.T) {
	cfg := validConfig()
	cfg.Api.Jwt.Mfa.Secrets = nil
	cfg.Api.Totp.EncryptionKey = ""
	err := validate(cfg)
	for _, want := range []string{"api.jwt.mfa.secrets (API_JWT_MFA_SECRETS)", "api.totp.encryption_key (API_TOTP_ENCRYPTION_KEY)"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("error = %v, want one naming %s", err, want)
		}
	}
}

func TestValidate_JwtSecretLength(t *testing.T) {
	short := strings.Repeat("s", 31)
	tests := []struct {
		name    string
		secrets []string
		wantErr string
	}{
		{"32 bytes", []string{strings.Repeat("s", 32)}, ""},
		{"31 bytes", []string{short}, "api.jwt.refresh_token.secrets (API_JWT_REFRESH_TOKEN_SECRETS) item 1 is 31 bytes"},
		{"short old secret after a good one", []string{strings.Repeat("n", 40), short}, "item 2 is 31 bytes"},
		{"multibyte characters count as bytes", []string{strings.Repeat("é", 16)}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.Api.Jwt.RefreshToken.Secrets = tt.secrets
			err := validate(cfg)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want one holding %q", err, tt.wantErr)
			}
			if strings.Contains(err.Error(), short) {
				t.Fatalf("error holds the secret: %v", err)
			}
		})
	}
}

func TestValidate_Distribution(t *testing.T) {
	cfg := validConfig()
	cfg.Distribution.ApiUrl = ""
	cfg.Distribution.ApiKey = ""
	cfg.Distribution.TokenSecret = ""
	err := validate(cfg)
	for _, want := range []string{"distribution.api_url (DISTRIBUTION_API_URL)", "distribution.api_key (DISTRIBUTION_API_KEY)", "distribution.token_secret (DISTRIBUTION_TOKEN_SECRET)"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("error = %v, want one naming %s", err, want)
		}
	}

	cfg = validConfig()
	cfg.Distribution.TokenSecret = strings.Repeat("d", 31)
	if err := validate(cfg); err == nil || !strings.Contains(err.Error(), "distribution.token_secret (DISTRIBUTION_TOKEN_SECRET) item 1 is 31 bytes") {
		t.Fatalf("31-byte token secret: error = %v, want one naming distribution.token_secret", err)
	}

	for _, exp := range []int64{0, 59} {
		cfg = validConfig()
		cfg.Distribution.TokenExp = exp
		if err := validate(cfg); err == nil || !strings.Contains(err.Error(), "distribution.token_exp (DISTRIBUTION_TOKEN_EXP)") {
			t.Fatalf("token_exp %d: error = %v, want one naming distribution.token_exp", exp, err)
		}
	}
	cfg = validConfig()
	cfg.Distribution.TokenExp = 60
	if err := validate(cfg); err != nil {
		t.Fatalf("token_exp 60: %v", err)
	}

	cfg = validConfig()
	cfg.Distribution.Enabled = false
	cfg.Distribution.ApiUrl = ""
	cfg.Distribution.ApiKey = ""
	cfg.Distribution.TokenSecret = ""
	cfg.Distribution.TokenExp = 0
	if err := validate(cfg); err != nil {
		t.Fatalf("disabled with empty distribution keys: %v", err)
	}
}

func TestValidate_MaxCompiledRules(t *testing.T) {
	for _, maxCompiledRules := range []int{0, -1} {
		cfg := validConfig()
		cfg.Engine.MaxCompiledRules = maxCompiledRules
		if err := validate(cfg); err == nil || !strings.Contains(err.Error(), "engine.max_compiled_rules (ENGINE_MAX_COMPILED_RULES)") {
			t.Fatalf("max_compiled_rules %d: error = %v, want one naming engine.max_compiled_rules", maxCompiledRules, err)
		}
	}
	cfg := validConfig()
	cfg.Engine.MaxCompiledRules = 1
	if err := validate(cfg); err != nil {
		t.Fatalf("max_compiled_rules 1: %v", err)
	}
}

func TestValidate_DevSecretsOnlyOnLoopback(t *testing.T) {
	file := viper.New()
	file.SetConfigFile("../../config-dev.yaml")
	if err := file.ReadInConfig(); err != nil {
		t.Fatalf("read config-dev.yaml: %v", err)
	}
	dev := &Config{}
	if err := file.Unmarshal(dev); err != nil {
		t.Fatalf("unmarshal config-dev.yaml: %v", err)
	}
	for _, addr := range []string{"localhost", "127.0.0.1", "::1"} {
		dev.Api.Server.Addr = addr
		if err := validate(dev); err != nil {
			t.Fatalf("config-dev.yaml on %s = %v, want it valid", addr, err)
		}
	}

	own := func(addr string) *Config {
		cfg := validConfig()
		cfg.Api.Server.Addr = addr
		cfg.Api.Proxy.Secret = strings.Repeat("x", 32)
		return cfg
	}
	tests := []struct {
		name string
		key  string
		use  func(cfg *Config)
	}{
		{"access token secret", "api.jwt.access_token.secrets (API_JWT_ACCESS_TOKEN_SECRETS)", func(cfg *Config) {
			cfg.Api.Jwt.AccessToken.Secrets = dev.Api.Jwt.AccessToken.Secrets
		}},
		{"old access token secret", "api.jwt.access_token.secrets (API_JWT_ACCESS_TOKEN_SECRETS)", func(cfg *Config) {
			cfg.Api.Jwt.AccessToken.Secrets = append(cfg.Api.Jwt.AccessToken.Secrets, dev.Api.Jwt.AccessToken.Secrets...)
		}},
		{"refresh token secret", "api.jwt.refresh_token.secrets (API_JWT_REFRESH_TOKEN_SECRETS)", func(cfg *Config) {
			cfg.Api.Jwt.RefreshToken.Secrets = dev.Api.Jwt.RefreshToken.Secrets
		}},
		{"email verification secret", "api.jwt.email_verification.secrets (API_JWT_EMAIL_VERIFICATION_SECRETS)", func(cfg *Config) {
			cfg.Api.Jwt.EmailVerification.Secrets = dev.Api.Jwt.EmailVerification.Secrets
		}},
		{"password reset secret", "api.jwt.password_reset.secrets (API_JWT_PASSWORD_RESET_SECRETS)", func(cfg *Config) {
			cfg.Api.Jwt.PasswordReset.Secrets = dev.Api.Jwt.PasswordReset.Secrets
		}},
		{"mfa secret", "api.jwt.mfa.secrets (API_JWT_MFA_SECRETS)", func(cfg *Config) {
			cfg.Api.Jwt.Mfa.Secrets = dev.Api.Jwt.Mfa.Secrets
		}},
		{"TOTP key", "api.totp.encryption_key (API_TOTP_ENCRYPTION_KEY)", func(cfg *Config) {
			cfg.Api.Totp.EncryptionKey = dev.Api.Totp.EncryptionKey
		}},
		{"proxy secret", "api.proxy.secret (API_PROXY_SECRET)", func(cfg *Config) {
			cfg.Api.Proxy.Secret = dev.Api.Proxy.Secret
		}},
		{"distribution API key", "distribution.api_key (DISTRIBUTION_API_KEY)", func(cfg *Config) {
			cfg.Distribution.ApiKey = dev.Distribution.ApiKey
		}},
		{"distribution token secret", "distribution.token_secret (DISTRIBUTION_TOKEN_SECRET)", func(cfg *Config) {
			cfg.Distribution.TokenSecret = dev.Distribution.TokenSecret
		}},
	}
	for _, addr := range []string{"0.0.0.0", "::", "10.0.0.5", "beacon.internal"} {
		if err := validate(own(addr)); err != nil {
			t.Fatalf("own secrets on %s = %v, want them valid", addr, err)
		}
		disabled := own(addr)
		disabled.Distribution.Enabled = false
		disabled.Distribution.ApiKey = dev.Distribution.ApiKey
		disabled.Distribution.TokenSecret = dev.Distribution.TokenSecret
		if err := validate(disabled); err != nil {
			t.Fatalf("disabled distribution with config-dev.yaml's keys on %s = %v, want it valid", addr, err)
		}
		for _, tt := range tests {
			t.Run(tt.name+" on "+addr, func(t *testing.T) {
				cfg := own(addr)
				tt.use(cfg)
				err := validate(cfg)
				if err == nil || !strings.Contains(err.Error(), tt.key+" holds a secret from config-dev.yaml") || !strings.Contains(err.Error(), `"`+addr+`"`) {
					t.Fatalf("error = %v, want one naming %s and %q", err, tt.key, addr)
				}
			})
		}
	}
}

func TestRedacted_HidesSecretsInTheLogLine(t *testing.T) {
	cfg := &Config{}
	cfg.Api.Jwt.AccessToken.Secrets = []string{"access-secret-new", "access-secret-old"}
	cfg.Api.Jwt.RefreshToken.Secrets = []string{"refresh-secret"}
	cfg.Api.Jwt.EmailVerification.Secrets = []string{"verification-secret"}
	cfg.Api.Jwt.PasswordReset.Secrets = []string{""}
	cfg.Api.Jwt.Mfa.Secrets = []string{"mfa-secret"}
	cfg.Api.Totp.EncryptionKey = "totp-key-secret"
	cfg.Api.Proxy.Secret = "proxy-secret"
	cfg.Mail.Smtp.Username = "mail-user"
	cfg.Mail.Smtp.Password = "mail-secret"
	cfg.Mail.Resend.ApiKey = "re_resend-secret"
	cfg.Database.Url = "postgres://beacon:db-secret@localhost:5432/beacon?sslmode=disable&sslpassword=key-secret"
	cfg.Distribution.ApiKey = "distribution-key-secret"
	cfg.Distribution.TokenSecret = "distribution-token-secret"

	var line bytes.Buffer
	slog.New(slog.NewTextHandler(&line, nil)).Info("Configuration loaded", "config", redacted(*cfg))

	for _, secret := range []string{"access-secret", "refresh-secret", "verification-secret", "mfa-secret", "totp-key-secret", "proxy-secret", "mail-secret", "resend-secret", "db-secret", "key-secret", "distribution-key-secret", "distribution-token-secret"} {
		if strings.Contains(line.String(), secret) {
			t.Errorf("log line holds %q: %s", secret, line.String())
		}
	}
	for _, kept := range []string{"Secrets:[xxxxx xxxxx]", "Secrets:[]", "mail-user", "beacon:xxxxx@localhost:5432/beacon", "sslmode=disable"} {
		if !strings.Contains(line.String(), kept) {
			t.Errorf("log line lacks %q: %s", kept, line.String())
		}
	}
	if cfg.Api.Jwt.AccessToken.Secrets[0] != "access-secret-new" || cfg.Mail.Smtp.Password != "mail-secret" ||
		cfg.Mail.Resend.ApiKey != "re_resend-secret" {
		t.Fatal("redacting changed the loaded configuration")
	}
}

func TestRedactDatabaseUrl(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want string
	}{
		{"password in userinfo", "postgres://beacon:secret@localhost:5432/beacon", "postgres://beacon:xxxxx@localhost:5432/beacon"},
		{"password in query", "postgres://localhost/beacon?password=secret&sslmode=disable", "postgres://localhost/beacon?password=xxxxx&sslmode=disable"},
		{"no password", "postgres://beacon@localhost/beacon", "postgres://beacon@localhost/beacon"},
		{"keyword form", "host=localhost password=secret", "xxxxx"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := redactDatabaseUrl(tt.url); got != tt.want {
				t.Fatalf("redactDatabaseUrl(%q) = %q, want %q", tt.url, got, tt.want)
			}
		})
	}
}

func validConfig() *Config {
	cfg := &Config{}
	cfg.Api.Server.Addr = "localhost"
	cfg.Api.Server.Port = "8080"
	cfg.Api.PublicUrl = "http://localhost:8080"
	cfg.Api.OAuth.AuthorizeUrl = "http://localhost:3000/oauth/authorize"
	cfg.Database.Url = "postgres://localhost/beacon"
	cfg.Engine.MaxCompiledRules = 1000
	cfg.Api.Jwt.Audience = "localhost"
	cfg.Api.Jwt.AccessToken.Secrets = []string{strings.Repeat("a", 32)}
	cfg.Api.Jwt.RefreshToken.Secrets = []string{strings.Repeat("r", 32)}
	cfg.Api.Jwt.EmailVerification.Secrets = []string{strings.Repeat("v", 32)}
	cfg.Api.Jwt.PasswordReset.Secrets = []string{strings.Repeat("p", 32)}
	cfg.Api.Jwt.Mfa.Secrets = []string{strings.Repeat("m", 32)}
	cfg.Api.Totp.EncryptionKey = "a2V5"
	cfg.Mail.Provider = MailProviderResend
	cfg.Mail.From = "Beacon <no-reply@beacon.dev>"
	cfg.Mail.VerifyUrl = "http://localhost:3000/verify-email"
	cfg.Mail.ResetPasswordUrl = "http://localhost:3000/reset-password"
	cfg.Mail.ForgotPasswordUrl = "http://localhost:3000/forgot-password"
	cfg.Mail.AcceptInvitationUrl = "http://localhost:3000/accept-invitation"
	cfg.Mail.AcceptOrganizationInvitationUrl = "http://localhost:3000/accept-organization-invitation"
	cfg.Distribution.Enabled = true
	cfg.Distribution.ApiUrl = "http://localhost:8000/api"
	cfg.Distribution.ApiKey = "distribution-api-key"
	cfg.Distribution.TokenSecret = strings.Repeat("d", 32)
	cfg.Distribution.TokenExp = 600
	return cfg
}
