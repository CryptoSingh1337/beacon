package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubTotp struct {
	err     error
	called  bool
	status  domain.GetTotpStatusQuery
	setup   domain.StartTotpSetupCommand
	enable  domain.EnableTotpCommand
	disable domain.DisableTotpCommand
}

func (s *stubTotp) GetTotpStatus(_ context.Context, query domain.GetTotpStatusQuery) (domain.TotpStatus, error) {
	s.called, s.status = true, query
	if s.err != nil {
		return domain.TotpStatus{}, s.err
	}
	return domain.TotpStatus{Enabled: true, RecoveryCodesLeft: 8}, nil
}

func (s *stubTotp) StartTotpSetup(_ context.Context, command domain.StartTotpSetupCommand) (domain.TotpSetup, error) {
	s.called, s.setup = true, command
	if s.err != nil {
		return domain.TotpSetup{}, s.err
	}
	return domain.TotpSetup{Secret: "JBSWY3DPEHPK3PXP", Uri: "otpauth://totp/Beacon:alice@example.com", QrCode: "data:image/png;base64,iVBOR"}, nil
}

func (s *stubTotp) EnableTotp(_ context.Context, command domain.EnableTotpCommand) ([]string, error) {
	s.called, s.enable = true, command
	if s.err != nil {
		return nil, s.err
	}
	return []string{"abcd-efgh-ijkl", "mnop-qrst-uvwx"}, nil
}

func (s *stubTotp) DisableTotp(_ context.Context, command domain.DisableTotpCommand) error {
	s.called, s.disable = true, command
	return s.err
}

func callTotp(t *testing.T, totp *stubTotp, method string, path string, body string) (int, result[map[string]any]) {
	t.Helper()
	h := NewTotpHandler(totp)
	e := echo.New()
	e.GET("/me/totp", h.GetStatus, signedIn)
	e.POST("/me/totp/setup", h.StartSetup, signedIn)
	e.POST("/me/totp/enable", h.Enable, signedIn)
	e.POST("/me/totp/disable", h.Disable, signedIn)

	status, _, res := serve[map[string]any](t, e, jsonRequest(method, path, body))
	return status, res
}

func TestTotp_GetStatus(t *testing.T) {
	totp := &stubTotp{}
	status, res := callTotp(t, totp, http.MethodGet, "/me/totp", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if totp.status != (domain.GetTotpStatusQuery{UserId: 1}) {
		t.Fatalf("query = %+v", totp.status)
	}
	if res.Data["enabled"] != true || res.Data["recovery_codes_left"] != float64(8) {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestTotp_StartSetup(t *testing.T) {
	tests := []struct {
		name string
		body string
		want domain.StartTotpSetupCommand
	}{
		{"with password", `{"password": "password1"}`, domain.StartTotpSetupCommand{UserId: 1, Email: "alice@example.com", Password: "password1", Ip: "192.0.2.1"}},
		{"without a body", "", domain.StartTotpSetupCommand{UserId: 1, Email: "alice@example.com", Ip: "192.0.2.1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			totp := &stubTotp{}
			status, res := callTotp(t, totp, http.MethodPost, "/me/totp/setup", tt.body)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
			}
			if totp.setup != tt.want {
				t.Fatalf("command = %+v, want %+v", totp.setup, tt.want)
			}
			want := map[string]any{"secret": "JBSWY3DPEHPK3PXP", "uri": "otpauth://totp/Beacon:alice@example.com", "qr_code": "data:image/png;base64,iVBOR"}
			for k, v := range want {
				if res.Data[k] != v {
					t.Fatalf("data[%q] = %v, want %v", k, res.Data[k], v)
				}
			}
		})
	}
}

func TestTotp_Enable(t *testing.T) {
	totp := &stubTotp{}
	status, res := callTotp(t, totp, http.MethodPost, "/me/totp/enable", `{"code": "123456"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if totp.enable != (domain.EnableTotpCommand{UserId: 1, Name: "Alice", Email: "alice@example.com", Code: "123456"}) {
		t.Fatalf("command = %+v", totp.enable)
	}
	codes, ok := res.Data["recovery_codes"].([]any)
	if !ok || len(codes) != 2 || codes[0] != "abcd-efgh-ijkl" {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestTotp_Disable(t *testing.T) {
	totp := &stubTotp{}
	status, res := callTotp(t, totp, http.MethodPost, "/me/totp/disable", `{"code": "abcd-efgh-ijkl"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if totp.disable != (domain.DisableTotpCommand{UserId: 1, Name: "Alice", Email: "alice@example.com", Code: "abcd-efgh-ijkl"}) {
		t.Fatalf("command = %+v", totp.disable)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestTotp_Error(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		err        error
		status     int
		message    string
		wantCalled bool
	}{
		{"setup malformed json", "/me/totp/setup", `{"password": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"setup wrong password", "/me/totp/setup", `{"password": "x"}`, fmt.Errorf("%w: current password is incorrect", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: current password is incorrect", true},
		{"setup already on", "/me/totp/setup", `{"password": "password1"}`, domain.ErrTotpEnabled, http.StatusConflict, domain.ErrTotpEnabled.Error(), true},
		{"setup too many attempts", "/me/totp/setup", `{"password": "password1"}`, domain.ErrTooManyAttempts, http.StatusTooManyRequests, domain.ErrTooManyAttempts.Error(), true},
		{"enable missing code", "/me/totp/enable", `{}`, nil, http.StatusBadRequest, "code is required", false},
		{"enable wrong code", "/me/totp/enable", `{"code": "000000"}`, fmt.Errorf("%w: code is incorrect", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: code is incorrect", true},
		{"enable no setup", "/me/totp/enable", `{"code": "000000"}`, fmt.Errorf("%w: no TOTP setup to confirm", domain.ErrNotFound), http.StatusNotFound, "not found: no TOTP setup to confirm", true},
		{"disable missing code", "/me/totp/disable", `{}`, nil, http.StatusBadRequest, "code is required", false},
		{"disable when off", "/me/totp/disable", `{"code": "000000"}`, domain.ErrTotpDisabled, http.StatusConflict, domain.ErrTotpDisabled.Error(), true},
		{"disable too many codes", "/me/totp/disable", `{"code": "000000"}`, domain.ErrTooManyCodeAttempts, http.StatusTooManyRequests, domain.ErrTooManyCodeAttempts.Error(), true},
		{"disable unexpected error", "/me/totp/disable", `{"code": "000000"}`, errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			totp := &stubTotp{err: tt.err}
			status, res := callTotp(t, totp, http.MethodPost, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if totp.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", totp.called, tt.wantCalled)
			}
			if res.Error == nil || res.Error.Message != tt.message {
				t.Fatalf("error = %+v, want message %q", res.Error, tt.message)
			}
			if res.Data != nil {
				t.Fatalf("data = %v, want null", res.Data)
			}
		})
	}
}
