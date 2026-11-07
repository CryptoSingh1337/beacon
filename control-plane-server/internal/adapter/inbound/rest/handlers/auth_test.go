package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubAuth struct {
	err     error
	mfa     bool
	called  bool
	signUp  domain.SignUpCommand
	signIn  domain.SignInQuery
	google  domain.GoogleSignInCommand
	code    domain.SignInWithCodeCommand
	refresh domain.RefreshTokenQuery
	verify  domain.VerifyEmailCommand
	forgot  domain.ForgotPasswordCommand
	reset   domain.ResetPasswordCommand
	change  domain.ChangePasswordCommand
	signOut domain.SignOutAllCommand
	profile domain.UpdateProfileCommand
}

func (s *stubAuth) SignUp(_ context.Context, command domain.SignUpCommand) (domain.User, error) {
	s.called, s.signUp = true, command
	if s.err != nil {
		return domain.User{}, s.err
	}
	return domain.User{
		Id:        1,
		Name:      command.Name,
		Email:     command.Email,
		Password:  new("hashed-secret"),
		CreatedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
	}, nil
}

func (s *stubAuth) SignIn(_ context.Context, query domain.SignInQuery) (domain.SignInResult, error) {
	s.called, s.signIn = true, query
	return s.signInResult()
}

func (s *stubAuth) SignInWithGoogle(_ context.Context, command domain.GoogleSignInCommand) (domain.SignInResult, error) {
	s.called, s.google = true, command
	return s.signInResult()
}

func (s *stubAuth) SignInWithCode(_ context.Context, command domain.SignInWithCodeCommand) (string, string, error) {
	s.called, s.code = true, command
	return s.tokens()
}

func (s *stubAuth) signInResult() (domain.SignInResult, error) {
	if s.mfa && s.err == nil {
		return domain.SignInResult{MfaToken: "mfa"}, nil
	}
	access, refresh, err := s.tokens()
	return domain.SignInResult{AccessToken: access, RefreshToken: refresh}, err
}

func (s *stubAuth) RefreshToken(_ context.Context, query domain.RefreshTokenQuery) (string, string, error) {
	s.called, s.refresh = true, query
	return s.tokens()
}

func (s *stubAuth) VerifyAccessToken(_ context.Context, _ domain.VerifyAccessTokenQuery) (domain.User, error) {
	return domain.User{}, s.err
}

func (s *stubAuth) VerifyApiKey(_ context.Context, _ domain.VerifyApiKeyQuery) (domain.AuthenticatedApiKey, error) {
	return domain.AuthenticatedApiKey{}, s.err
}

func (s *stubAuth) VerifyUserApiKey(_ context.Context, _ domain.VerifyApiKeyQuery) (domain.User, domain.UserApiKey, error) {
	return domain.User{}, domain.UserApiKey{}, s.err
}

func (s *stubAuth) VerifyOAuthToken(_ context.Context, _ domain.VerifyOAuthTokenQuery) (domain.User, domain.OAuthGrant, error) {
	return domain.User{}, domain.OAuthGrant{}, s.err
}

func (s *stubAuth) VerifyEmail(_ context.Context, command domain.VerifyEmailCommand) (domain.User, error) {
	s.called, s.verify = true, command
	if s.err != nil {
		return domain.User{}, s.err
	}
	verifiedAt := time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)
	return domain.User{Id: 1, Name: "Alice", Email: "alice@example.com", EmailVerifiedAt: &verifiedAt, CreatedAt: verifiedAt}, nil
}

func (s *stubAuth) ForgotPassword(_ context.Context, command domain.ForgotPasswordCommand) error {
	s.called, s.forgot = true, command
	return s.err
}

func (s *stubAuth) ResetPassword(_ context.Context, command domain.ResetPasswordCommand) (domain.User, error) {
	s.called, s.reset = true, command
	if s.err != nil {
		return domain.User{}, s.err
	}
	return domain.User{Id: 1, Name: "Alice", Email: "alice@example.com", Password: new("hashed-secret"), CreatedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)}, nil
}

func (s *stubAuth) ChangePassword(_ context.Context, command domain.ChangePasswordCommand) (string, string, error) {
	s.called, s.change = true, command
	return s.tokens()
}

func (s *stubAuth) SignOutAll(_ context.Context, command domain.SignOutAllCommand) error {
	s.called, s.signOut = true, command
	return s.err
}

func (s *stubAuth) UpdateProfile(_ context.Context, command domain.UpdateProfileCommand) (domain.User, error) {
	s.called, s.profile = true, command
	if s.err != nil {
		return domain.User{}, s.err
	}
	return domain.User{Id: command.UserId, Name: command.Name, Email: "alice@example.com", Image: command.Image, Password: new("hashed-secret"), CreatedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)}, nil
}

func (s *stubAuth) tokens() (string, string, error) {
	if s.err != nil {
		return "", "", s.err
	}
	return "access", "refresh", nil
}

func postAuth(t *testing.T, auth *stubAuth, path string, body string) (int, string, result[map[string]any]) {
	t.Helper()
	h := NewAuthHandler(auth)
	e := echo.New()
	e.POST("/sign-up", h.SignUp)
	e.POST("/sign-in", h.SignIn)
	e.POST("/sign-in/google", h.SignInWithGoogle)
	e.POST("/sign-in/mfa", h.SignInWithCode)
	e.POST("/refresh-token", h.RefreshToken)
	e.POST("/verify-email", h.VerifyEmail)
	e.POST("/forgot-password", h.ForgotPassword)
	e.POST("/reset-password", h.ResetPassword)
	e.POST("/change-password", h.ChangePassword, signedIn)
	e.POST("/sign-out-all", h.SignOutAll, signedIn)

	return serve[map[string]any](t, e, jsonRequest(http.MethodPost, path, body))
}

func TestSignUp(t *testing.T) {
	auth := &stubAuth{}
	status, body, res := postAuth(t, auth, "/sign-up", `{"name": "Alice", "email": "alice@example.com", "password": "password1"}`)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	want := domain.SignUpCommand{Name: "Alice", Email: "alice@example.com", Password: "password1"}
	if auth.signUp != want {
		t.Fatalf("command = %+v, want %+v", auth.signUp, want)
	}
	if res.Data["id"] != float64(1) || res.Data["email"] != "alice@example.com" || res.Data["name"] != "Alice" || res.Data["has_password"] != true {
		t.Fatalf("data = %v", res.Data)
	}
	if strings.Contains(body, `"password"`) || strings.Contains(body, "hashed-secret") {
		t.Fatalf("response leaks the password: %s", body)
	}
}

func TestVerifyEmail(t *testing.T) {
	auth := &stubAuth{}
	status, _, res := postAuth(t, auth, "/verify-email", `{"token": "verification-token"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if auth.verify != (domain.VerifyEmailCommand{Token: "verification-token"}) {
		t.Fatalf("command = %+v", auth.verify)
	}
	if res.Data["email"] != "alice@example.com" || res.Data["email_verified_at"] == nil {
		t.Fatalf("data = %v, want the verified user", res.Data)
	}
}

func TestForgotPassword(t *testing.T) {
	auth := &stubAuth{}
	status, _, res := postAuth(t, auth, "/forgot-password", `{"email": "alice@example.com"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if auth.forgot != (domain.ForgotPasswordCommand{Email: "alice@example.com"}) {
		t.Fatalf("command = %+v", auth.forgot)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestResetPassword(t *testing.T) {
	auth := &stubAuth{}
	status, body, res := postAuth(t, auth, "/reset-password", `{"token": "reset-token", "password": "new-password"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if auth.reset != (domain.ResetPasswordCommand{Token: "reset-token", Password: "new-password"}) {
		t.Fatalf("command = %+v", auth.reset)
	}
	if res.Data["email"] != "alice@example.com" {
		t.Fatalf("data = %v, want the user", res.Data)
	}
	if strings.Contains(body, "hashed-secret") {
		t.Fatalf("response leaks the password: %s", body)
	}
}

func TestSignOutAll(t *testing.T) {
	auth := &stubAuth{}
	status, _, res := postAuth(t, auth, "/sign-out-all", `{}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if auth.signOut != (domain.SignOutAllCommand{UserId: 1}) {
		t.Fatalf("command = %+v", auth.signOut)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestTokenRoutes(t *testing.T) {
	tests := []struct {
		path  string
		body  string
		check func(*stubAuth) bool
	}{
		{"/sign-in", `{"email": "alice@example.com", "password": "password1"}`, func(a *stubAuth) bool {
			return a.signIn == domain.SignInQuery{Email: "alice@example.com", Password: "password1", Ip: "192.0.2.1"}
		}},
		{"/sign-in/google", `{"id_token": "google-token"}`, func(a *stubAuth) bool {
			return a.google == domain.GoogleSignInCommand{IdToken: "google-token"}
		}},
		{"/sign-in/mfa", `{"mfa_token": "mfa", "code": "123456"}`, func(a *stubAuth) bool {
			return a.code == domain.SignInWithCodeCommand{MfaToken: "mfa", Code: "123456"}
		}},
		{"/refresh-token", `{"refresh_token": "old-refresh"}`, func(a *stubAuth) bool {
			return a.refresh == domain.RefreshTokenQuery{RefreshToken: "old-refresh"}
		}},
		{"/change-password", `{"current_password": "old-password", "new_password": "new-password"}`, func(a *stubAuth) bool {
			return a.change == domain.ChangePasswordCommand{Email: "alice@example.com", CurrentPassword: "old-password", NewPassword: "new-password", Ip: "192.0.2.1"}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			auth := &stubAuth{}
			status, _, res := postAuth(t, auth, tt.path, tt.body)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
			}
			if !tt.check(auth) {
				t.Fatalf("service got %+v", auth)
			}
			want := map[string]any{"access_token": "access", "refresh_token": "refresh", "token_type": "Bearer"}
			for k, v := range want {
				if res.Data[k] != v {
					t.Fatalf("data[%q] = %v, want %v", k, res.Data[k], v)
				}
			}
		})
	}
}

func TestSignIn_NeedsCode(t *testing.T) {
	tests := []struct {
		path string
		body string
	}{
		{"/sign-in", `{"email": "alice@example.com", "password": "password1"}`},
		{"/sign-in/google", `{"id_token": "google-token"}`},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			status, _, res := postAuth(t, &stubAuth{mfa: true}, tt.path, tt.body)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
			}
			if len(res.Data) != 1 || res.Data["mfa_token"] != "mfa" {
				t.Fatalf("data = %v, want only mfa_token", res.Data)
			}
		})
	}
}

func TestAuth_Error(t *testing.T) {
	const (
		signIn         = `{"email": "alice@example.com", "password": "password1"}`
		changePassword = `{"current_password": "old-password", "new_password": "new-password"}`
	)
	tests := []struct {
		name       string
		path       string
		body       string
		err        error
		status     int
		message    string
		wantCalled bool
	}{
		{"sign-up malformed json", "/sign-up", `{"name": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"sign-up missing password", "/sign-up", `{"name": "A", "email": "a@example.com"}`, nil, http.StatusBadRequest, "name, email and password are required", false},
		{"sign-up invalid input", "/sign-up", `{"name": "A", "email": "a@example.com", "password": "x"}`, fmt.Errorf("%w: password too short", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: password too short", true},
		{"sign-up email taken", "/sign-up", `{"name": "A", "email": "a@example.com", "password": "password1"}`, domain.ErrEmailTaken, http.StatusConflict, domain.ErrEmailTaken.Error(), true},
		{"sign-in missing email", "/sign-in", `{"password": "password1"}`, nil, http.StatusBadRequest, "email and password are required", false},
		{"sign-in bad credentials", "/sign-in", signIn, domain.ErrInvalidCredentials, http.StatusUnauthorized, domain.ErrInvalidCredentials.Error(), true},
		{"sign-in locked", "/sign-in", signIn, domain.ErrUserLocked, http.StatusForbidden, domain.ErrUserLocked.Error(), true},
		{"sign-in too many attempts", "/sign-in", signIn, domain.ErrTooManyAttempts, http.StatusTooManyRequests, domain.ErrTooManyAttempts.Error(), true},
		{"sign-in unexpected error", "/sign-in", signIn, errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
		{"google missing token", "/sign-in/google", `{}`, nil, http.StatusBadRequest, "id_token is required", false},
		{"google invalid token", "/sign-in/google", `{"id_token": "x"}`, domain.ErrInvalidToken, http.StatusUnauthorized, domain.ErrInvalidToken.Error(), true},
		{"google unverified email", "/sign-in/google", `{"id_token": "x"}`, domain.ErrEmailNotVerified, http.StatusForbidden, domain.ErrEmailNotVerified.Error(), true},
		{"google account changed", "/sign-in/google", `{"id_token": "x"}`, domain.ErrAccountChanged, http.StatusConflict, domain.ErrAccountChanged.Error(), true},
		{"code missing code", "/sign-in/mfa", `{"mfa_token": "mfa"}`, nil, http.StatusBadRequest, "mfa_token and code are required", false},
		{"code wrong code", "/sign-in/mfa", `{"mfa_token": "mfa", "code": "000000"}`, fmt.Errorf("%w: code is incorrect", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: code is incorrect", true},
		{"code expired token", "/sign-in/mfa", `{"mfa_token": "x", "code": "000000"}`, domain.ErrInvalidToken, http.StatusUnauthorized, domain.ErrInvalidToken.Error(), true},
		{"code too many attempts", "/sign-in/mfa", `{"mfa_token": "mfa", "code": "000000"}`, domain.ErrTooManyCodeAttempts, http.StatusTooManyRequests, domain.ErrTooManyCodeAttempts.Error(), true},
		{"refresh missing token", "/refresh-token", `{}`, nil, http.StatusBadRequest, "refresh_token is required", false},
		{"refresh invalid token", "/refresh-token", `{"refresh_token": "x"}`, domain.ErrInvalidToken, http.StatusUnauthorized, domain.ErrInvalidToken.Error(), true},
		{"verify missing token", "/verify-email", `{}`, nil, http.StatusBadRequest, "token is required", false},
		{"verify invalid token", "/verify-email", `{"token": "x"}`, domain.ErrInvalidToken, http.StatusUnauthorized, domain.ErrInvalidToken.Error(), true},
		{"forgot missing email", "/forgot-password", `{}`, nil, http.StatusBadRequest, "email is required", false},
		{"forgot invalid email", "/forgot-password", `{"email": "x"}`, fmt.Errorf("%w: email is invalid", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: email is invalid", true},
		{"reset missing password", "/reset-password", `{"token": "x"}`, nil, http.StatusBadRequest, "token and password are required", false},
		{"reset invalid token", "/reset-password", `{"token": "x", "password": "new-password"}`, domain.ErrInvalidToken, http.StatusUnauthorized, domain.ErrInvalidToken.Error(), true},
		{"reset short password", "/reset-password", `{"token": "x", "password": "short"}`, fmt.Errorf("%w: password too short", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: password too short", true},
		{"change missing new password", "/change-password", `{"current_password": "old-password"}`, nil, http.StatusBadRequest, "current_password and new_password are required", false},
		{"change wrong current password", "/change-password", changePassword, fmt.Errorf("%w: current password is incorrect", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: current password is incorrect", true},
		{"change too many attempts", "/change-password", changePassword, domain.ErrTooManyAttempts, http.StatusTooManyRequests, domain.ErrTooManyAttempts.Error(), true},
		{"sign out all unexpected error", "/sign-out-all", `{}`, errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &stubAuth{err: tt.err}
			status, _, res := postAuth(t, auth, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if auth.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", auth.called, tt.wantCalled)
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

func getCurrentUser(t *testing.T, user any) (int, result[map[string]any]) {
	t.Helper()
	e := echo.New()
	e.GET("/me", NewAuthHandler(&stubAuth{}).CurrentUser, func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if user != nil {
				c.Set("user", user)
			}
			return next(c)
		}
	})

	status, _, res := serve[map[string]any](t, e, httptest.NewRequest(http.MethodGet, "/me", nil))
	return status, res
}

func TestCurrentUser(t *testing.T) {
	status, res := getCurrentUser(t, domain.User{
		Id:        7,
		Name:      "Alice",
		Email:     "alice@example.com",
		Image:     "https://example.com/alice.png",
		CreatedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := map[string]any{"id": float64(7), "name": "Alice", "email": "alice@example.com", "image": "https://example.com/alice.png"}
	for k, v := range want {
		if res.Data[k] != v {
			t.Fatalf("data[%q] = %v, want %v", k, res.Data[k], v)
		}
	}
}

func TestCurrentUser_NoUser(t *testing.T) {
	status, res := getCurrentUser(t, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", status, http.StatusUnauthorized)
	}
	if res.Error == nil || res.Data != nil {
		t.Fatalf("response = %+v, want an error and no data", res)
	}
}

func putProfile(t *testing.T, auth *stubAuth, body string) (int, string, result[map[string]any]) {
	t.Helper()
	e := echo.New()
	e.PUT("/me", NewAuthHandler(auth).UpdateProfile, signedIn)
	return serve[map[string]any](t, e, jsonRequest(http.MethodPut, "/me", body))
}

func TestUpdateProfile(t *testing.T) {
	tests := []struct {
		name string
		body string
		want domain.UpdateProfileCommand
	}{
		{"name and picture", `{"name": "Asha Rao", "image": "https://cdn.example.com/a.png"}`, domain.UpdateProfileCommand{UserId: 1, CurrentName: "Alice", Name: "Asha Rao", Image: "https://cdn.example.com/a.png"}},
		{"null picture", `{"name": "Asha Rao", "image": null}`, domain.UpdateProfileCommand{UserId: 1, CurrentName: "Alice", Name: "Asha Rao"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &stubAuth{}
			status, body, res := putProfile(t, auth, tt.body)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
			}
			if auth.profile != tt.want {
				t.Fatalf("command = %+v, want %+v", auth.profile, tt.want)
			}
			want := map[string]any{"id": float64(1), "name": tt.want.Name, "email": "alice@example.com", "image": tt.want.Image}
			for k, v := range want {
				if res.Data[k] != v {
					t.Fatalf("data[%q] = %v, want %v", k, res.Data[k], v)
				}
			}
			if strings.Contains(body, `"password"`) || strings.Contains(body, "hashed-secret") {
				t.Fatalf("response leaks the password: %s", body)
			}
		})
	}
}

func TestUpdateProfile_Error(t *testing.T) {
	const profile = `{"name": "Asha Rao", "image": "https://cdn.example.com/a.png"}`
	tests := []struct {
		name       string
		body       string
		err        error
		status     int
		message    string
		wantCalled bool
	}{
		{"malformed json", `{"name": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"missing name", `{"image": "https://cdn.example.com/a.png"}`, nil, http.StatusBadRequest, "name is required", false},
		{"invalid picture", profile, fmt.Errorf("%w: image must be an https URL", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: image must be an https URL", true},
		{"user gone", profile, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"unexpected error", profile, errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &stubAuth{err: tt.err}
			status, _, res := putProfile(t, auth, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if auth.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", auth.called, tt.wantCalled)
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
