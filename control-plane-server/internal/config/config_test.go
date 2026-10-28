package config

import (
	"strings"
	"testing"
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

func validConfig() *Config {
	cfg := &Config{}
	cfg.Api.Server.Addr = "localhost"
	cfg.Api.Server.Port = "8080"
	cfg.Database.Url = "postgres://localhost/beacon"
	cfg.Api.Jwt.Audience = "localhost"
	cfg.Api.Jwt.AccessToken.Secrets = []string{"access"}
	cfg.Api.Jwt.RefreshToken.Secrets = []string{"refresh"}
	cfg.Api.Jwt.EmailVerification.Secrets = []string{"verification"}
	cfg.Api.Jwt.PasswordReset.Secrets = []string{"reset"}
	cfg.Mail.Host = "localhost"
	cfg.Mail.Port = "587"
	cfg.Mail.From = "Beacon <no-reply@beacon.dev>"
	cfg.Mail.VerifyUrl = "http://localhost:3000/verify-email"
	cfg.Mail.ResetPasswordUrl = "http://localhost:3000/reset-password"
	cfg.Mail.ForgotPasswordUrl = "http://localhost:3000/forgot-password"
	cfg.Mail.AcceptInvitationUrl = "http://localhost:3000/accept-invitation"
	cfg.Mail.AcceptOrganizationInvitationUrl = "http://localhost:3000/accept-organization-invitation"
	return cfg
}
