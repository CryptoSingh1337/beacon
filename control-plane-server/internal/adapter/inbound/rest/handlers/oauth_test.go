package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

var testOAuthServer = OAuthServer{PublicUrl: "https://api.beacon.dev", AuthorizeUrl: "https://app.beacon.dev/oauth/authorize"}

type stubOAuth struct {
	err       error
	secret    string
	grants    []domain.OAuthGrant
	register  domain.RegisterOAuthClientCommand
	check     domain.CheckOAuthAuthorizationQuery
	authorize domain.AuthorizeOAuthClientCommand
	exchange  *domain.ExchangeOAuthCodeCommand
	refresh   *domain.RefreshOAuthTokensCommand
	list      domain.ListOAuthGrantsQuery
	revoke    domain.RevokeOAuthGrantCommand
}

var stubTokens = domain.OAuthTokens{AccessToken: "bcn_o_access", RefreshToken: "refresh", ExpiresIn: time.Hour}

func (s *stubOAuth) RegisterOAuthClient(_ context.Context, command domain.RegisterOAuthClientCommand) (domain.OAuthClient, string, error) {
	s.register = command
	client := domain.OAuthClient{Id: 9, Key: "k3VqzBxr7y2MabcdEfgHiw", Name: command.Name, RedirectUris: command.RedirectUris,
		TokenEndpointAuthMethod: command.TokenEndpointAuthMethod, CreatedAt: time.Unix(1794230400, 0)}
	return client, s.secret, s.err
}

func (s *stubOAuth) CheckOAuthAuthorization(_ context.Context, query domain.CheckOAuthAuthorizationQuery) (domain.OAuthClient, error) {
	s.check = query
	return domain.OAuthClient{Id: 9, Key: query.ClientId, Name: "Claude"}, s.err
}

func (s *stubOAuth) AuthorizeOAuthClient(_ context.Context, command domain.AuthorizeOAuthClientCommand) (string, error) {
	s.authorize = command
	return "the-code", s.err
}

func (s *stubOAuth) ExchangeOAuthCode(_ context.Context, command domain.ExchangeOAuthCodeCommand) (domain.OAuthTokens, error) {
	s.exchange = &command
	return stubTokens, s.err
}

func (s *stubOAuth) RefreshOAuthTokens(_ context.Context, command domain.RefreshOAuthTokensCommand) (domain.OAuthTokens, error) {
	s.refresh = &command
	return stubTokens, s.err
}

func (s *stubOAuth) ListOAuthGrants(_ context.Context, query domain.ListOAuthGrantsQuery) (domain.Page[domain.OAuthGrant], error) {
	s.list = query
	return domain.Page[domain.OAuthGrant]{Items: s.grants}, s.err
}

func (s *stubOAuth) RevokeOAuthGrant(_ context.Context, command domain.RevokeOAuthGrantCommand) error {
	s.revoke = command
	return s.err
}

func serveOAuth(t *testing.T, oauth *stubOAuth, req *http.Request) (int, http.Header, map[string]any) {
	t.Helper()
	h := NewOAuthHandler(oauth, testOAuthServer)
	e := echo.New()
	e.HTTPErrorHandler = ErrorHandler
	e.GET("/.well-known/oauth-protected-resource/mcp", h.ProtectedResource)
	e.GET("/.well-known/oauth-authorization-server", h.AuthorizationServer)
	e.POST("/oauth/register", h.Register)
	e.POST("/oauth/token", h.Token)
	e.GET("/oauth/authorize", h.CheckAuthorization, signedIn)
	e.POST("/oauth/authorize", h.Authorize, signedIn)
	e.GET("/me/oauth-grants", h.ListGrants, signedIn)
	e.DELETE("/me/oauth-grants/:grantId", h.RevokeGrant, signedIn)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decoding response %q: %v", rec.Body.String(), err)
	}
	return rec.Code, rec.Header(), body
}

func formRequest(path string, form url.Values) *http.Request {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationForm)
	return req
}

func asJson(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func TestOAuthMetadata(t *testing.T) {
	_, _, resource := serveOAuth(t, &stubOAuth{}, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource/mcp", nil))
	want := `{"authorization_servers":["https://api.beacon.dev"],"bearer_methods_supported":["header"],` +
		`"resource":"https://api.beacon.dev/mcp","resource_name":"Beacon","scopes_supported":["mcp"]}`
	if got := asJson(t, resource); got != want {
		t.Fatalf("protected resource = %s, want %s", got, want)
	}

	_, _, server := serveOAuth(t, &stubOAuth{}, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-authorization-server", nil))
	want = `{"authorization_endpoint":"https://app.beacon.dev/oauth/authorize","code_challenge_methods_supported":["S256"],` +
		`"grant_types_supported":["authorization_code","refresh_token"],"issuer":"https://api.beacon.dev",` +
		`"registration_endpoint":"https://api.beacon.dev/oauth/register","response_types_supported":["code"],` +
		`"scopes_supported":["mcp"],"token_endpoint":"https://api.beacon.dev/oauth/token",` +
		`"token_endpoint_auth_methods_supported":["none","client_secret_post","client_secret_basic"]}`
	if got := asJson(t, server); got != want {
		t.Fatalf("authorization server = %s, want %s", got, want)
	}
}

func TestRegisterOAuthClient(t *testing.T) {
	oauth := &stubOAuth{secret: "the-secret"}
	status, _, body := serveOAuth(t, oauth, jsonRequest(http.MethodPost, "/oauth/register",
		`{"client_name":"Claude","redirect_uris":["https://claude.ai/api/mcp/auth_callback"],"grant_types":["authorization_code"],`+
			`"response_types":["code"],"token_endpoint_auth_method":"client_secret_post","scope":"claudeai","logo_uri":"https://claude.ai/logo.png"}`))
	want := `{"client_id":"k3VqzBxr7y2MabcdEfgHiw","client_id_issued_at":1794230400,"client_name":"Claude",` +
		`"client_secret":"the-secret","client_secret_expires_at":0,"grant_types":["authorization_code","refresh_token"],` +
		`"redirect_uris":["https://claude.ai/api/mcp/auth_callback"],"response_types":["code"],"token_endpoint_auth_method":"client_secret_post"}`
	if got := asJson(t, body); status != http.StatusCreated || got != want {
		t.Fatalf("Register = %d %s, want 201 %s", status, got, want)
	}
	command := domain.RegisterOAuthClientCommand{Name: "Claude", RedirectUris: []string{"https://claude.ai/api/mcp/auth_callback"},
		GrantTypes: []string{"authorization_code"}, ResponseTypes: []string{"code"}, TokenEndpointAuthMethod: "client_secret_post"}
	if asJson(t, oauth.register) != asJson(t, command) {
		t.Fatalf("command = %+v, want %+v", oauth.register, command)
	}

	_, _, body = serveOAuth(t, &stubOAuth{}, jsonRequest(http.MethodPost, "/oauth/register", `{"redirect_uris":["https://claude.ai/cb"],"token_endpoint_auth_method":"none"}`))
	if _, ok := body["client_secret"]; ok {
		t.Fatalf("public client got a secret: %v", body)
	}
	if _, ok := body["client_secret_expires_at"]; ok {
		t.Fatalf("public client got a secret expiry: %v", body)
	}
}

func TestRegisterOAuthClient_Errors(t *testing.T) {
	refused := &stubOAuth{err: domain.OAuthError{Code: domain.OAuthInvalidRedirectUri, Description: "bad URI"}}
	status, _, body := serveOAuth(t, refused, jsonRequest(http.MethodPost, "/oauth/register", `{"redirect_uris":["http://claude.ai"]}`))
	if got := asJson(t, body); status != http.StatusBadRequest || got != `{"error":"invalid_redirect_uri","error_description":"bad URI"}` {
		t.Fatalf("Register = %d %s, want an OAuth error", status, got)
	}
	status, _, body = serveOAuth(t, &stubOAuth{}, jsonRequest(http.MethodPost, "/oauth/register", `{"redirect_uris":"https://claude.ai"}`))
	if got := asJson(t, body); status != http.StatusBadRequest || got != `{"error":"invalid_client_metadata","error_description":"invalid request body"}` {
		t.Fatalf("Register = %d %s, want invalid_client_metadata", status, got)
	}
}

func TestOAuthToken_AuthorizationCode(t *testing.T) {
	oauth := &stubOAuth{}
	status, _, body := serveOAuth(t, oauth, formRequest("/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "code": {"the-code"}, "redirect_uri": {"https://claude.ai/cb"},
		"code_verifier": {"verifier"}, "client_id": {"k3Vq"}, "client_secret": {"s3cret"}, "resource": {"https://api.beacon.dev/mcp/"},
	}))
	want := `{"access_token":"bcn_o_access","expires_in":3600,"refresh_token":"refresh","scope":"mcp","token_type":"Bearer"}`
	if got := asJson(t, body); status != http.StatusOK || got != want {
		t.Fatalf("Token = %d %s, want %s", status, got, want)
	}
	command := domain.ExchangeOAuthCodeCommand{ClientId: "k3Vq", ClientSecret: "s3cret", Code: "the-code", RedirectUri: "https://claude.ai/cb", CodeVerifier: "verifier"}
	if oauth.exchange == nil || *oauth.exchange != command || oauth.refresh != nil {
		t.Fatalf("exchange = %+v, want %+v", oauth.exchange, command)
	}
}

func TestOAuthToken_JsonBody(t *testing.T) {
	oauth := &stubOAuth{}
	status, _, body := serveOAuth(t, oauth, jsonRequest(http.MethodPost, "/oauth/token",
		`{"grant_type":"authorization_code","code":"the-code","redirect_uri":"https://claude.ai/cb","code_verifier":"verifier","client_id":"k3Vq"}`))
	if status != http.StatusOK || body["access_token"] != "bcn_o_access" {
		t.Fatalf("Token = %d %v", status, body)
	}
	command := domain.ExchangeOAuthCodeCommand{ClientId: "k3Vq", Code: "the-code", RedirectUri: "https://claude.ai/cb", CodeVerifier: "verifier"}
	if oauth.exchange == nil || *oauth.exchange != command {
		t.Fatalf("exchange = %+v, want %+v", oauth.exchange, command)
	}
}

func TestOAuthToken_RefreshWithBasicAuth(t *testing.T) {
	oauth := &stubOAuth{}
	req := formRequest("/oauth/token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {"refresh"}, "client_id": {"ignored"}})
	req.SetBasicAuth("k3Vq", "s3cret")
	if status, _, body := serveOAuth(t, oauth, req); status != http.StatusOK || body["access_token"] != "bcn_o_access" {
		t.Fatalf("Token = %d %v", status, body)
	}
	command := domain.RefreshOAuthTokensCommand{ClientId: "k3Vq", ClientSecret: "s3cret", RefreshToken: "refresh"}
	if oauth.refresh == nil || *oauth.refresh != command || oauth.exchange != nil {
		t.Fatalf("refresh = %+v, want %+v", oauth.refresh, command)
	}
}

func TestOAuthToken_Errors(t *testing.T) {
	for _, tt := range []struct {
		name         string
		form         url.Values
		basic        bool
		err          error
		status       int
		want         string
		authenticate string
	}{
		{"no grant type", url.Values{}, false, nil, 400, `{"error":"invalid_request","error_description":"grant_type is required"}`, ""},
		{"other grant type", url.Values{"grant_type": {"client_credentials"}}, false, nil, 400,
			`{"error":"unsupported_grant_type","error_description":"grant_type must be authorization_code or refresh_token"}`, ""},
		{"foreign resource", url.Values{"grant_type": {"refresh_token"}, "resource": {"https://evil.example/mcp"}}, false, nil, 400,
			`{"error":"invalid_target","error_description":"resource must be https://api.beacon.dev/mcp"}`, ""},
		{"refused grant", url.Values{"grant_type": {"refresh_token"}}, false, domain.OAuthError{Code: domain.OAuthInvalidGrant, Description: "gone"}, 400,
			`{"error":"invalid_grant","error_description":"gone"}`, ""},
		{"refused client", url.Values{"grant_type": {"refresh_token"}}, false, domain.OAuthError{Code: domain.OAuthInvalidClient, Description: "unknown client"}, 401,
			`{"error":"invalid_client","error_description":"unknown client"}`, ""},
		{"refused basic client", url.Values{"grant_type": {"refresh_token"}}, true, domain.OAuthError{Code: domain.OAuthInvalidClient, Description: "unknown client"}, 401,
			`{"error":"invalid_client","error_description":"unknown client"}`, `Basic realm="beacon"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := formRequest("/oauth/token", tt.form)
			if tt.basic {
				req.SetBasicAuth("k3Vq", "wrong")
			}
			status, header, body := serveOAuth(t, &stubOAuth{err: tt.err}, req)
			if got := asJson(t, body); status != tt.status || got != tt.want || header.Get(echo.HeaderWWWAuthenticate) != tt.authenticate {
				t.Fatalf("Token = %d %s (WWW-Authenticate %q), want %d %s", status, got, header.Get(echo.HeaderWWWAuthenticate), tt.status, tt.want)
			}
		})
	}
}

func TestCheckOAuthAuthorization(t *testing.T) {
	oauth := &stubOAuth{}
	query := "client_id=k3Vq&redirect_uri=https%3A%2F%2Fclaude.ai%2Fcb&response_type=code&code_challenge=abc&code_challenge_method=S256" +
		"&state=xyz&scope=claudeai&resource=https%3A%2F%2Fapi.beacon.dev%2Fmcp"
	status, _, body := serveOAuth(t, oauth, httptest.NewRequest(http.MethodGet, "/oauth/authorize?"+query, nil))
	if got := asJson(t, body); status != http.StatusOK || got != `{"data":{"client_id":"k3Vq","client_name":"Claude","redirect_uri":"https://claude.ai/cb"}}` {
		t.Fatalf("CheckAuthorization = %d %s", status, got)
	}
	want := domain.CheckOAuthAuthorizationQuery{ClientId: "k3Vq", RedirectUri: "https://claude.ai/cb", ResponseType: "code", CodeChallenge: "abc", CodeChallengeMethod: "S256"}
	if oauth.check != want {
		t.Fatalf("query = %+v, want %+v", oauth.check, want)
	}

	status, _, body = serveOAuth(t, &stubOAuth{}, httptest.NewRequest(http.MethodGet, "/oauth/authorize?client_id=k3Vq&resource=https%3A%2F%2Fevil.example%2Fmcp", nil))
	if got := asJson(t, body); status != http.StatusBadRequest || got != `{"error":{"message":"invalid input: resource must be https://api.beacon.dev/mcp"}}` {
		t.Fatalf("CheckAuthorization = %d %s, want a Beacon 400", status, got)
	}
}

func TestAuthorizeOAuthClient(t *testing.T) {
	oauth := &stubOAuth{}
	status, _, body := serveOAuth(t, oauth, jsonRequest(http.MethodPost, "/oauth/authorize",
		`{"client_id":"k3Vq","redirect_uri":"https://claude.ai/cb?tab=connectors","response_type":"code","code_challenge":"abc",`+
			`"code_challenge_method":"S256","state":"xyz","user_id":99}`))
	data, _ := body["data"].(map[string]any)
	if status != http.StatusOK || len(data) != 1 || data["redirect_to"] != "https://claude.ai/cb?code=the-code&state=xyz&tab=connectors" {
		t.Fatalf("Authorize = %d %v", status, body)
	}
	want := domain.AuthorizeOAuthClientCommand{UserId: 1, CheckOAuthAuthorizationQuery: domain.CheckOAuthAuthorizationQuery{
		ClientId: "k3Vq", RedirectUri: "https://claude.ai/cb?tab=connectors", ResponseType: "code", CodeChallenge: "abc", CodeChallengeMethod: "S256"}}
	if oauth.authorize != want {
		t.Fatalf("command = %+v, want %+v", oauth.authorize, want)
	}

	_, _, body = serveOAuth(t, &stubOAuth{}, jsonRequest(http.MethodPost, "/oauth/authorize", `{"client_id":"k3Vq","redirect_uri":"https://claude.ai/cb"}`))
	if body["data"].(map[string]any)["redirect_to"] != "https://claude.ai/cb?code=the-code" {
		t.Fatalf("Authorize without state = %v, want no state", body)
	}

	status, _, body = serveOAuth(t, &stubOAuth{err: domain.ErrInvalidInput}, jsonRequest(http.MethodPost, "/oauth/authorize", `{"client_id":"k3Vq"}`))
	if status != http.StatusBadRequest || body["error"] == nil {
		t.Fatalf("Authorize = %d %v, want the service's 400", status, body)
	}
}

func TestOAuthGrants(t *testing.T) {
	lastUsed := time.Date(2026, 11, 8, 10, 0, 0, 0, time.UTC)
	oauth := &stubOAuth{grants: []domain.OAuthGrant{{Id: 4, UserId: 1, ClientKey: "k3Vq", ClientName: "Claude", RedirectUri: "https://claude.ai/cb",
		AccessTokenHash: "access-hash", RefreshTokenHash: "refresh-hash", LastUsedAt: &lastUsed, CreatedAt: time.Date(2026, 11, 8, 9, 0, 0, 0, time.UTC)}}}
	status, _, body := serveOAuth(t, oauth, httptest.NewRequest(http.MethodGet, "/me/oauth-grants?limit=10&user_id=99", nil))
	want := `{"data":{"items":[{"client_id":"k3Vq","client_name":"Claude","created_at":"2026-11-08T09:00:00Z","id":4,` +
		`"last_used_at":"2026-11-08T10:00:00Z","redirect_uri":"https://claude.ai/cb"}],"next_cursor":null}}`
	if got := asJson(t, body); status != http.StatusOK || got != want {
		t.Fatalf("ListGrants = %d %s, want %s", status, got, want)
	}
	if oauth.list != (domain.ListOAuthGrantsQuery{UserId: 1, Page: domain.PageRequest{Limit: 10}}) {
		t.Fatalf("query = %+v", oauth.list)
	}

	if status, _, _ := serveOAuth(t, oauth, httptest.NewRequest(http.MethodDelete, "/me/oauth-grants/4", nil)); status != http.StatusOK || oauth.revoke != (domain.RevokeOAuthGrantCommand{UserId: 1, GrantId: 4}) {
		t.Fatalf("RevokeGrant = %d, command %+v", status, oauth.revoke)
	}
	if status, _, _ := serveOAuth(t, &stubOAuth{err: domain.ErrNotFound}, httptest.NewRequest(http.MethodDelete, "/me/oauth-grants/4", nil)); status != http.StatusNotFound {
		t.Fatalf("RevokeGrant of a missing grant = %d, want 404", status)
	}
	if status, _, _ := serveOAuth(t, &stubOAuth{}, httptest.NewRequest(http.MethodDelete, "/me/oauth-grants/x", nil)); status != http.StatusBadRequest {
		t.Fatalf("RevokeGrant of a bad id = %d, want 400", status)
	}
}
