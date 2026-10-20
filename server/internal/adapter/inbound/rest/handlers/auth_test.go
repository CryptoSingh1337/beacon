package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
)

type stubAuth struct {
	err     error
	called  bool
	signUp  domain.SignUpCommand
	signIn  domain.SignInQuery
	google  domain.GoogleSignInCommand
	refresh domain.RefreshTokenQuery
	current domain.CurrentUserQuery
}

func (s *stubAuth) SignUp(_ context.Context, command domain.SignUpCommand) (domain.User, error) {
	s.called, s.signUp = true, command
	if s.err != nil {
		return domain.User{}, s.err
	}
	password := "hashed-secret"
	return domain.User{
		Id:        1,
		Name:      command.Name,
		Email:     command.Email,
		Password:  &password,
		CreatedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
	}, nil
}

func (s *stubAuth) SignIn(_ context.Context, query domain.SignInQuery) (string, string, error) {
	s.called, s.signIn = true, query
	return s.tokens()
}

func (s *stubAuth) SignInWithGoogle(_ context.Context, command domain.GoogleSignInCommand) (string, string, error) {
	s.called, s.google = true, command
	return s.tokens()
}

func (s *stubAuth) RefreshToken(_ context.Context, query domain.RefreshTokenQuery) (string, string, error) {
	s.called, s.refresh = true, query
	return s.tokens()
}

func (s *stubAuth) VerifyAccessToken(_ context.Context, _ domain.VerifyAccessTokenQuery) (domain.User, error) {
	return domain.User{}, s.err
}

func (s *stubAuth) CurrentUser(_ context.Context, query domain.CurrentUserQuery) (domain.User, error) {
	s.called, s.current = true, query
	if s.err != nil {
		return domain.User{}, s.err
	}
	return domain.User{
		Id:        query.UserId,
		Name:      "Alice",
		Email:     "alice@example.com",
		Image:     "https://example.com/alice.png",
		CreatedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
	}, nil
}

func (s *stubAuth) tokens() (string, string, error) {
	if s.err != nil {
		return "", "", s.err
	}
	return "access", "refresh", nil
}

type authResult struct {
	Data  map[string]any `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func postAuth(t *testing.T, auth *stubAuth, path string, body string) (int, string, authResult) {
	t.Helper()
	h := NewAuthHandler(auth)
	e := echo.New()
	e.POST("/sign-up", h.SignUp)
	e.POST("/sign-in", h.SignIn)
	e.POST("/sign-in/google", h.SignInWithGoogle)
	e.POST("/refresh-token", h.RefreshToken)

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	var res authResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decoding response %q: %v", rec.Body.String(), err)
	}
	return rec.Code, rec.Body.String(), res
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
	if res.Data["id"] != float64(1) || res.Data["email"] != "alice@example.com" || res.Data["name"] != "Alice" {
		t.Fatalf("data = %v", res.Data)
	}
	if strings.Contains(body, "password") || strings.Contains(body, "hashed-secret") {
		t.Fatalf("response leaks the password: %s", body)
	}
}

func TestTokenRoutes(t *testing.T) {
	tests := []struct {
		path  string
		body  string
		check func(*stubAuth) bool
	}{
		{"/sign-in", `{"email": "alice@example.com", "password": "password1"}`, func(a *stubAuth) bool {
			return a.signIn == domain.SignInQuery{Email: "alice@example.com", Password: "password1"}
		}},
		{"/sign-in/google", `{"id_token": "google-token"}`, func(a *stubAuth) bool {
			return a.google == domain.GoogleSignInCommand{IdToken: "google-token"}
		}},
		{"/refresh-token", `{"refresh_token": "old-refresh"}`, func(a *stubAuth) bool {
			return a.refresh == domain.RefreshTokenQuery{RefreshToken: "old-refresh"}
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

func TestAuth_Error(t *testing.T) {
	const signIn = `{"email": "alice@example.com", "password": "password1"}`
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
		{"sign-in unexpected error", "/sign-in", signIn, errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
		{"google missing token", "/sign-in/google", `{}`, nil, http.StatusBadRequest, "id_token is required", false},
		{"google invalid token", "/sign-in/google", `{"id_token": "x"}`, domain.ErrInvalidToken, http.StatusUnauthorized, domain.ErrInvalidToken.Error(), true},
		{"google unverified email", "/sign-in/google", `{"id_token": "x"}`, domain.ErrEmailNotVerified, http.StatusForbidden, domain.ErrEmailNotVerified.Error(), true},
		{"refresh missing token", "/refresh-token", `{}`, nil, http.StatusBadRequest, "refresh_token is required", false},
		{"refresh invalid token", "/refresh-token", `{"refresh_token": "x"}`, domain.ErrInvalidToken, http.StatusUnauthorized, domain.ErrInvalidToken.Error(), true},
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

func getCurrentUser(t *testing.T, auth *stubAuth, userId any) (int, authResult) {
	t.Helper()
	h := NewAuthHandler(auth)
	e := echo.New()
	e.GET("/me", h.CurrentUser, func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if userId != nil {
				c.Set("user", userId)
			}
			return next(c)
		}
	})

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/me", nil))

	var res authResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decoding response %q: %v", rec.Body.String(), err)
	}
	return rec.Code, res
}

func TestCurrentUser(t *testing.T) {
	auth := &stubAuth{}
	status, res := getCurrentUser(t, auth, uint64(7))
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if auth.current != (domain.CurrentUserQuery{UserId: 7}) {
		t.Fatalf("query = %+v, want user 7", auth.current)
	}
	want := map[string]any{"id": float64(7), "name": "Alice", "email": "alice@example.com", "image": "https://example.com/alice.png"}
	for k, v := range want {
		if res.Data[k] != v {
			t.Fatalf("data[%q] = %v, want %v", k, res.Data[k], v)
		}
	}
}

func TestCurrentUser_Error(t *testing.T) {
	tests := []struct {
		name       string
		userId     any
		err        error
		status     int
		wantCalled bool
	}{
		{"no user in context", nil, nil, http.StatusUnauthorized, false},
		{"deleted user", uint64(7), domain.ErrInvalidToken, http.StatusUnauthorized, true},
		{"locked user", uint64(7), domain.ErrUserLocked, http.StatusForbidden, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &stubAuth{err: tt.err}
			status, res := getCurrentUser(t, auth, tt.userId)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if auth.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", auth.called, tt.wantCalled)
			}
			if res.Error == nil || res.Data != nil {
				t.Fatalf("response = %+v, want an error and no data", res)
			}
		})
	}
}
