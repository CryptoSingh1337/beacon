package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const (
	rfcVerifier    = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	rfcChallenge   = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	claudeRedirect = "https://claude.ai/api/mcp/auth_callback"
)

type fakeOAuthClients struct {
	clients []domain.OAuthClient
	err     error
	findErr error
}

func (f *fakeOAuthClients) Create(_ context.Context, client domain.OAuthClient) (domain.OAuthClient, error) {
	if f.err != nil {
		return domain.OAuthClient{}, f.err
	}
	client.Id = uint64(len(f.clients) + 1)
	f.clients = append(f.clients, client)
	return client, nil
}

func (f *fakeOAuthClients) FindByKey(_ context.Context, key string) (domain.OAuthClient, error) {
	if f.findErr != nil {
		return domain.OAuthClient{}, f.findErr
	}
	for _, client := range f.clients {
		if client.Key == key {
			return client, nil
		}
	}
	return domain.OAuthClient{}, domain.ErrNotFound
}

type fakeOAuthCodes struct {
	codes []domain.OAuthCode
}

func (f *fakeOAuthCodes) Create(_ context.Context, code domain.OAuthCode) (domain.OAuthCode, error) {
	code.Id = uint64(len(f.codes) + 1)
	f.codes = append(f.codes, code)
	return code, nil
}

func (f *fakeOAuthCodes) Use(_ context.Context, codeHash string, usedAt time.Time) (domain.OAuthCode, error) {
	for i, code := range f.codes {
		if code.CodeHash == codeHash && code.UsedAt == nil && code.ExpiresAt.After(usedAt) {
			f.codes[i].UsedAt = &usedAt
			return f.codes[i], nil
		}
	}
	return domain.OAuthCode{}, domain.ErrNotFound
}

type usedRefreshToken struct {
	grantId uint64
	hash    string
	usedAt  time.Time
}

type fakeOAuthGrants struct {
	grants       []domain.OAuthGrant
	used         []usedRefreshToken
	marked       []markedUse
	listedUserId uint64
	listedAt     time.Time
	revoked      [2]uint64
	revokedAll   uint64
}

func (f *fakeOAuthGrants) Create(_ context.Context, grant domain.OAuthGrant) (domain.OAuthGrant, error) {
	grant.Id = uint64(len(f.grants) + 1)
	f.grants = append(f.grants, grant)
	return grant, nil
}

func (f *fakeOAuthGrants) FindByAccessTokenHash(_ context.Context, accessTokenHash string) (domain.OAuthGrant, error) {
	for _, grant := range f.grants {
		if grant.AccessTokenHash == accessTokenHash {
			return grant, nil
		}
	}
	return domain.OAuthGrant{}, domain.ErrNotFound
}

func (f *fakeOAuthGrants) FindByRefreshTokenHash(_ context.Context, refreshTokenHash string) (domain.OAuthGrant, error) {
	for _, grant := range f.grants {
		if grant.RefreshTokenHash == refreshTokenHash {
			return grant, nil
		}
	}
	return domain.OAuthGrant{}, domain.ErrNotFound
}

func (f *fakeOAuthGrants) Rotate(_ context.Context, grant domain.OAuthGrant, previousRefreshTokenHash string, usedAt time.Time) (domain.OAuthGrant, error) {
	for i, stored := range f.grants {
		if stored.Id == grant.Id && stored.RefreshTokenHash == previousRefreshTokenHash && !stored.IsDeleted {
			f.grants[i] = grant
			f.used = append(f.used, usedRefreshToken{grantId: grant.Id, hash: previousRefreshTokenHash, usedAt: usedAt})
			return grant, nil
		}
	}
	return domain.OAuthGrant{}, domain.ErrNotFound
}

func (f *fakeOAuthGrants) RevokeByUsedRefreshToken(_ context.Context, refreshTokenHash string, oauthClientId uint64, usedBefore time.Time) (domain.OAuthGrant, error) {
	for _, used := range f.used {
		if used.hash != refreshTokenHash || used.usedAt.After(usedBefore) {
			continue
		}
		for i, stored := range f.grants {
			if stored.Id == used.grantId && stored.OAuthClientId == oauthClientId && !stored.IsDeleted {
				f.grants[i].IsDeleted = true
				return f.grants[i], nil
			}
		}
	}
	return domain.OAuthGrant{}, domain.ErrNotFound
}

func (f *fakeOAuthGrants) FindByUser(_ context.Context, userId uint64, now time.Time, _ domain.PageRequest) (domain.Page[domain.OAuthGrant], error) {
	f.listedUserId, f.listedAt = userId, now
	return domain.Page[domain.OAuthGrant]{Items: f.grants}, nil
}

func (f *fakeOAuthGrants) MarkUsed(_ context.Context, id uint64, usedAt time.Time, lastUsedBefore time.Time) error {
	f.marked = append(f.marked, markedUse{id: id, usedAt: usedAt, lastUsedBefore: lastUsedBefore})
	return nil
}

func (f *fakeOAuthGrants) Delete(_ context.Context, userId uint64, id uint64) (domain.OAuthGrant, error) {
	f.revoked = [2]uint64{userId, id}
	return domain.OAuthGrant{}, nil
}

func (f *fakeOAuthGrants) DeleteByUser(_ context.Context, userId uint64) error {
	f.revokedAll = userId
	return nil
}

type oauthFixture struct {
	svc     *OAuthDomainService
	clients *fakeOAuthClients
	codes   *fakeOAuthCodes
	grants  *fakeOAuthGrants
	clock   time.Time
}

func newOAuthFixture() *oauthFixture {
	f := &oauthFixture{clients: &fakeOAuthClients{}, codes: &fakeOAuthCodes{}, grants: &fakeOAuthGrants{}, clock: now}
	f.svc = NewOAuthDomainService(f.clients, f.codes, f.grants)
	f.svc.now = func() time.Time { return f.clock }
	return f
}

func (f *oauthFixture) register(t *testing.T, method string, redirectUris ...string) (domain.OAuthClient, string) {
	t.Helper()
	command := domain.RegisterOAuthClientCommand{Name: "Claude", RedirectUris: redirectUris, TokenEndpointAuthMethod: method}
	client, secret, err := f.svc.RegisterClient(context.Background(), command)
	if err != nil {
		t.Fatalf("RegisterClient: %v", err)
	}
	return client, secret
}

func (f *oauthFixture) authorize(t *testing.T, client domain.OAuthClient, redirectUri string) string {
	t.Helper()
	_, code, err := f.svc.Authorize(context.Background(), domain.AuthorizeOAuthClientCommand{
		UserId:                       3,
		CheckOAuthAuthorizationQuery: authorizationQuery(client.Key, redirectUri),
	})
	if err != nil {
		t.Fatalf("Authorize: %v", err)
	}
	return code
}

func (f *oauthFixture) connect(t *testing.T) (domain.OAuthClient, domain.OAuthTokens) {
	t.Helper()
	client, _ := f.register(t, domain.OAuthAuthNone, claudeRedirect)
	code := f.authorize(t, client, claudeRedirect)
	_, tokens, err := f.svc.ExchangeCode(context.Background(), domain.ExchangeOAuthCodeCommand{
		ClientId: client.Key, Code: code, RedirectUri: claudeRedirect, CodeVerifier: rfcVerifier,
	})
	if err != nil {
		t.Fatalf("ExchangeCode: %v", err)
	}
	return client, tokens
}

func authorizationQuery(clientId string, redirectUri string) domain.CheckOAuthAuthorizationQuery {
	return domain.CheckOAuthAuthorizationQuery{
		ClientId:            clientId,
		RedirectUri:         redirectUri,
		ResponseType:        "code",
		CodeChallenge:       rfcChallenge,
		CodeChallengeMethod: "S256",
	}
}

func oauthErrorCode(err error) string {
	if oauthErr, ok := errors.AsType[domain.OAuthError](err); ok {
		return oauthErr.Code
	}
	return ""
}

func TestRegisterOAuthClient(t *testing.T) {
	f := newOAuthFixture()

	public, secret := f.register(t, domain.OAuthAuthNone, claudeRedirect)
	if secret != "" || public.SecretHash != nil || public.TokenEndpointAuthMethod != "none" {
		t.Fatalf("public client = %+v, secret %q; want no secret", public, secret)
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_-]{22}$`).MatchString(public.Key) || public.Name != "Claude" || !public.CreatedAt.Equal(now) {
		t.Fatalf("public client = %+v, want a 22-character client_id, its name and the time", public)
	}

	confidential, secret := f.register(t, "", "http://127.0.0.1:33418/callback")
	if confidential.TokenEndpointAuthMethod != "client_secret_basic" || !regexp.MustCompile(`^[a-z2-7]{26}$`).MatchString(secret) {
		t.Fatalf("client = %+v, secret %q; want client_secret_basic by default with a random secret", confidential, secret)
	}
	if confidential.SecretHash == nil || *confidential.SecretHash != hashToken(secret) {
		t.Fatalf("secret hash = %v, want the secret's SHA-256 only", confidential.SecretHash)
	}

	unnamed, _, err := f.svc.RegisterClient(context.Background(), domain.RegisterOAuthClientCommand{
		Name: "  ", RedirectUris: []string{"https://chatgpt.com/connector_platform_oauth_redirect"}, TokenEndpointAuthMethod: "none",
	})
	if err != nil || unnamed.Name != "chatgpt.com" {
		t.Fatalf("unnamed client = %+v, %v; want the redirect host as its name", unnamed, err)
	}
}

func TestRegisterOAuthClient_Rejected(t *testing.T) {
	for _, tt := range []struct {
		name    string
		command domain.RegisterOAuthClientCommand
		code    string
	}{
		{"no redirect URIs", domain.RegisterOAuthClientCommand{}, "invalid_redirect_uri"},
		{"too many redirect URIs", domain.RegisterOAuthClientCommand{RedirectUris: make([]string, 11)}, "invalid_redirect_uri"},
		{"http off loopback", domain.RegisterOAuthClientCommand{RedirectUris: []string{"http://claude.ai/callback"}}, "invalid_redirect_uri"},
		{"custom scheme", domain.RegisterOAuthClientCommand{RedirectUris: []string{"cursor://anysphere.cursor-mcp/oauth/callback"}}, "invalid_redirect_uri"},
		{"javascript", domain.RegisterOAuthClientCommand{RedirectUris: []string{"javascript:alert(1)"}}, "invalid_redirect_uri"},
		{"relative", domain.RegisterOAuthClientCommand{RedirectUris: []string{"/callback"}}, "invalid_redirect_uri"},
		{"fragment", domain.RegisterOAuthClientCommand{RedirectUris: []string{"https://claude.ai/callback#x"}}, "invalid_redirect_uri"},
		{"user info", domain.RegisterOAuthClientCommand{RedirectUris: []string{"https://me@claude.ai/callback"}}, "invalid_redirect_uri"},
		{"long URI", domain.RegisterOAuthClientCommand{RedirectUris: []string{"https://claude.ai/" + strings.Repeat("a", 2048)}}, "invalid_redirect_uri"},
		{"other grant type", domain.RegisterOAuthClientCommand{RedirectUris: []string{claudeRedirect}, GrantTypes: []string{"client_credentials"}}, "invalid_client_metadata"},
		{"refresh only", domain.RegisterOAuthClientCommand{RedirectUris: []string{claudeRedirect}, GrantTypes: []string{"refresh_token"}}, "invalid_client_metadata"},
		{"token response", domain.RegisterOAuthClientCommand{RedirectUris: []string{claudeRedirect}, ResponseTypes: []string{"token"}}, "invalid_client_metadata"},
		{"other auth method", domain.RegisterOAuthClientCommand{RedirectUris: []string{claudeRedirect}, TokenEndpointAuthMethod: "private_key_jwt"}, "invalid_client_metadata"},
		{"long name", domain.RegisterOAuthClientCommand{RedirectUris: []string{claudeRedirect}, Name: strings.Repeat("a", 256)}, "invalid_client_metadata"},
		{"NUL in the name", domain.RegisterOAuthClientCommand{RedirectUris: []string{claudeRedirect}, Name: "a\x00b"}, "invalid_client_metadata"},
		{"override in the name", domain.RegisterOAuthClientCommand{RedirectUris: []string{claudeRedirect}, Name: "Claude\u202Eevil"}, "invalid_client_metadata"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newOAuthFixture()
			_, secret, err := f.svc.RegisterClient(context.Background(), tt.command)
			if oauthErrorCode(err) != tt.code || secret != "" || len(f.clients.clients) != 0 {
				t.Fatalf("RegisterClient = %q, %v; stored %d clients; want %s", secret, err, len(f.clients.clients), tt.code)
			}
		})
	}
}

func TestCheckOAuthAuthorization(t *testing.T) {
	f := newOAuthFixture()
	client, _ := f.register(t, domain.OAuthAuthNone, claudeRedirect, "http://localhost:33418/callback")
	for _, tt := range []struct {
		name  string
		query func(q *domain.CheckOAuthAuthorizationQuery)
		want  string
	}{
		{"registered redirect", func(q *domain.CheckOAuthAuthorizationQuery) {}, ""},
		{"loopback on another port", func(q *domain.CheckOAuthAuthorizationQuery) { q.RedirectUri = "http://localhost:51022/callback" }, ""},
		{"loopback on another path", func(q *domain.CheckOAuthAuthorizationQuery) { q.RedirectUri = "http://localhost:33418/other" }, "redirect_uri isn't registered"},
		{"https on another port", func(q *domain.CheckOAuthAuthorizationQuery) {
			q.RedirectUri = "https://claude.ai:8443/api/mcp/auth_callback"
		}, "redirect_uri isn't registered"},
		{"another host", func(q *domain.CheckOAuthAuthorizationQuery) {
			q.RedirectUri = "https://evil.example/api/mcp/auth_callback"
		}, "redirect_uri isn't registered"},
		{"no redirect", func(q *domain.CheckOAuthAuthorizationQuery) { q.RedirectUri = "" }, "redirect_uri is required"},
		{"no client", func(q *domain.CheckOAuthAuthorizationQuery) { q.ClientId = "" }, "client_id is required"},
		{"unknown client", func(q *domain.CheckOAuthAuthorizationQuery) { q.ClientId = "x7Qm3kV2T0ab9LwZp4R1sA" }, "unknown client_id"},
		{"token response", func(q *domain.CheckOAuthAuthorizationQuery) { q.ResponseType = "token" }, "response_type must be code"},
		{"no challenge", func(q *domain.CheckOAuthAuthorizationQuery) { q.CodeChallenge = "" }, "code_challenge must be"},
		{"short challenge", func(q *domain.CheckOAuthAuthorizationQuery) { q.CodeChallenge = "abc" }, "code_challenge must be"},
		{"plain method", func(q *domain.CheckOAuthAuthorizationQuery) { q.CodeChallengeMethod = "plain" }, "code_challenge_method must be S256"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			query := authorizationQuery(client.Key, claudeRedirect)
			tt.query(&query)
			got, err := f.svc.CheckAuthorization(context.Background(), query)
			if tt.want == "" {
				if err != nil || got.Id != client.Id {
					t.Fatalf("CheckAuthorization = %+v, %v; want the client", got, err)
				}
				return
			}
			if !errors.Is(err, domain.ErrInvalidInput) || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("CheckAuthorization err = %v, want invalid input %q", err, tt.want)
			}
		})
	}
}

func TestAuthorizeOAuthClient(t *testing.T) {
	f := newOAuthFixture()
	client, _ := f.register(t, domain.OAuthAuthNone, "http://localhost:33418/callback")

	code := f.authorize(t, client, "http://localhost:51022/callback")

	stored := f.codes.codes[0]
	if len(code) != 26 || stored.CodeHash != hashToken(code) || stored.UserId != 3 || stored.OAuthClientId != client.Id {
		t.Fatalf("code %q stored as %+v, want its hash for user 3 and the client", code, stored)
	}
	if stored.RedirectUri != "http://localhost:51022/callback" || stored.CodeChallenge != rfcChallenge || !stored.ExpiresAt.Equal(now.Add(5*time.Minute)) {
		t.Fatalf("code = %+v, want the redirect sent, the challenge and 5 minutes", stored)
	}

	_, _, err := f.svc.Authorize(context.Background(), domain.AuthorizeOAuthClientCommand{UserId: 3, CheckOAuthAuthorizationQuery: authorizationQuery(client.Key, claudeRedirect)})
	if !errors.Is(err, domain.ErrInvalidInput) || len(f.codes.codes) != 1 {
		t.Fatalf("Authorize err = %v with %d codes, want the check to refuse before a code is made", err, len(f.codes.codes))
	}
}

func TestExchangeOAuthCode(t *testing.T) {
	f := newOAuthFixture()
	client, tokens := f.connect(t)

	if !regexp.MustCompile(`^bcn_o_[a-z2-7]{26}$`).MatchString(tokens.AccessToken) || !regexp.MustCompile(`^[a-z2-7]{26}$`).MatchString(tokens.RefreshToken) {
		t.Fatalf("tokens = %+v, want a bcn_o_ access token and a random refresh token", tokens)
	}
	if tokens.ExpiresIn != time.Hour {
		t.Fatalf("expires in %v, want an hour", tokens.ExpiresIn)
	}
	grant := f.grants.grants[0]
	if grant.UserId != 3 || grant.OAuthClientId != client.Id || grant.RedirectUri != claudeRedirect || !grant.CreatedAt.Equal(now) {
		t.Fatalf("grant = %+v, want user 3 and the client", grant)
	}
	if grant.AccessTokenHash != hashToken(tokens.AccessToken) || grant.RefreshTokenHash != hashToken(tokens.RefreshToken) {
		t.Fatalf("grant = %+v, want the tokens' hashes only", grant)
	}
	if !grant.AccessTokenExpiresAt.Equal(now.Add(time.Hour)) || !grant.RefreshTokenExpiresAt.Equal(now.Add(30*24*time.Hour)) {
		t.Fatalf("grant expiries = %v, %v; want an hour and 30 days", grant.AccessTokenExpiresAt, grant.RefreshTokenExpiresAt)
	}
	if f.codes.codes[0].UsedAt == nil {
		t.Fatal("code wasn't marked used")
	}
}

func TestExchangeOAuthCode_Rejected(t *testing.T) {
	for _, tt := range []struct {
		name    string
		command func(c *domain.ExchangeOAuthCodeCommand, other domain.OAuthClient)
		later   time.Duration
		code    string
	}{
		{"wrong verifier", func(c *domain.ExchangeOAuthCodeCommand, _ domain.OAuthClient) {
			c.CodeVerifier = strings.Repeat("a", 43)
		}, 0, "invalid_grant"},
		{"no verifier", func(c *domain.ExchangeOAuthCodeCommand, _ domain.OAuthClient) { c.CodeVerifier = "" }, 0, "invalid_grant"},
		{"another redirect", func(c *domain.ExchangeOAuthCodeCommand, _ domain.OAuthClient) {
			c.RedirectUri = "https://claude.ai/other"
		}, 0, "invalid_grant"},
		{"another client", func(c *domain.ExchangeOAuthCodeCommand, other domain.OAuthClient) { c.ClientId = other.Key }, 0, "invalid_grant"},
		{"unknown code", func(c *domain.ExchangeOAuthCodeCommand, _ domain.OAuthClient) { c.Code = "nope" }, 0, "invalid_grant"},
		{"expired code", func(c *domain.ExchangeOAuthCodeCommand, _ domain.OAuthClient) {}, 5 * time.Minute, "invalid_grant"},
		{"no code", func(c *domain.ExchangeOAuthCodeCommand, _ domain.OAuthClient) { c.Code = "" }, 0, "invalid_request"},
		{"no client", func(c *domain.ExchangeOAuthCodeCommand, _ domain.OAuthClient) { c.ClientId = "" }, 0, "invalid_request"},
		{"unknown client", func(c *domain.ExchangeOAuthCodeCommand, _ domain.OAuthClient) {
			c.ClientId = "x7Qm3kV2T0ab9LwZp4R1sA"
		}, 0, "invalid_client"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newOAuthFixture()
			client, _ := f.register(t, domain.OAuthAuthNone, claudeRedirect, "https://claude.ai/other")
			other, _ := f.register(t, domain.OAuthAuthNone, claudeRedirect)
			code := f.authorize(t, client, claudeRedirect)
			f.clock = now.Add(tt.later)
			command := domain.ExchangeOAuthCodeCommand{ClientId: client.Key, Code: code, RedirectUri: claudeRedirect, CodeVerifier: rfcVerifier}
			tt.command(&command, other)
			_, tokens, err := f.svc.ExchangeCode(context.Background(), command)
			if oauthErrorCode(err) != tt.code || tokens.AccessToken != "" || len(f.grants.grants) != 0 {
				t.Fatalf("ExchangeCode = %+v, %v; %d grants; want %s", tokens, err, len(f.grants.grants), tt.code)
			}
		})
	}
}

func TestExchangeOAuthCode_CodeWorksOnce(t *testing.T) {
	f := newOAuthFixture()
	client, _ := f.register(t, domain.OAuthAuthNone, claudeRedirect)
	code := f.authorize(t, client, claudeRedirect)
	command := domain.ExchangeOAuthCodeCommand{ClientId: client.Key, Code: code, RedirectUri: claudeRedirect, CodeVerifier: strings.Repeat("a", 43)}
	if _, _, err := f.svc.ExchangeCode(context.Background(), command); oauthErrorCode(err) != "invalid_grant" {
		t.Fatalf("first ExchangeCode err = %v, want invalid_grant for the wrong verifier", err)
	}
	command.CodeVerifier = rfcVerifier
	if _, _, err := f.svc.ExchangeCode(context.Background(), command); oauthErrorCode(err) != "invalid_grant" {
		t.Fatalf("second ExchangeCode err = %v, want invalid_grant: a failed exchange still uses the code", err)
	}
}

func TestExchangeOAuthCode_ClientSecret(t *testing.T) {
	for _, tt := range []struct {
		name   string
		secret func(secret string) string
		code   string
	}{
		{"right secret", func(secret string) string { return secret }, ""},
		{"no secret", func(string) string { return "" }, "invalid_client"},
		{"wrong secret", func(secret string) string { return secret + "x" }, "invalid_client"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newOAuthFixture()
			client, secret := f.register(t, domain.OAuthAuthClientSecretPost, claudeRedirect)
			code := f.authorize(t, client, claudeRedirect)
			_, _, err := f.svc.ExchangeCode(context.Background(), domain.ExchangeOAuthCodeCommand{
				ClientId: client.Key, ClientSecret: tt.secret(secret), Code: code, RedirectUri: claudeRedirect, CodeVerifier: rfcVerifier,
			})
			if oauthErrorCode(err) != tt.code || (tt.code == "" && err != nil) {
				t.Fatalf("ExchangeCode err = %v, want %q", err, tt.code)
			}
			if tt.code != "" && f.codes.codes[0].UsedAt != nil {
				t.Fatal("a refused client used up the code")
			}
		})
	}
}

func TestExchangeOAuthCode_ClientIdPostgresRefuses(t *testing.T) {
	f := newOAuthFixture()
	f.clients.findErr = fmt.Errorf("%w: text can't contain NUL characters or invalid UTF-8", domain.ErrInvalidInput)

	_, _, err := f.svc.ExchangeCode(context.Background(), domain.ExchangeOAuthCodeCommand{ClientId: "a\x00b", Code: "code"})
	if oauthErrorCode(err) != "invalid_client" {
		t.Fatalf("ExchangeCode err = %v, want invalid_client", err)
	}
}

func TestRefreshOAuthTokens(t *testing.T) {
	f := newOAuthFixture()
	client, first := f.connect(t)
	f.clock = now.Add(2 * time.Hour)

	grant, second, err := f.svc.Refresh(context.Background(), domain.RefreshOAuthTokensCommand{ClientId: client.Key, RefreshToken: first.RefreshToken})
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if second.AccessToken == first.AccessToken || second.RefreshToken == first.RefreshToken || grant.Id != 1 {
		t.Fatalf("Refresh = %+v, want new tokens on the same grant", second)
	}
	stored := f.grants.grants[0]
	if stored.AccessTokenHash != hashToken(second.AccessToken) || stored.RefreshTokenHash != hashToken(second.RefreshToken) {
		t.Fatalf("grant = %+v, want the new tokens' hashes", stored)
	}
	if !stored.AccessTokenExpiresAt.Equal(f.clock.Add(time.Hour)) || !stored.RefreshTokenExpiresAt.Equal(f.clock.Add(30*24*time.Hour)) {
		t.Fatalf("grant expiries = %v, %v; want them counted from the refresh", stored.AccessTokenExpiresAt, stored.RefreshTokenExpiresAt)
	}

	if _, _, err := f.svc.Refresh(context.Background(), domain.RefreshOAuthTokensCommand{ClientId: client.Key, RefreshToken: first.RefreshToken}); err != errInvalidRefresh {
		t.Fatalf("Refresh with the old token err = %v, want %v", err, errInvalidRefresh)
	}
	if _, err := f.svc.Authenticate(context.Background(), first.AccessToken); !errors.Is(err, errUnknownOAuthToken) {
		t.Fatalf("Authenticate with the old access token err = %v, want unknown", err)
	}
}

func TestRefreshOAuthTokens_Reuse(t *testing.T) {
	for _, tt := range []struct {
		name      string
		after     time.Duration
		rotations int
		another   bool
		revoked   bool
		want      error
	}{
		{"within the grace", 59 * time.Second, 1, false, false, errInvalidRefresh},
		{"at the end of the grace", time.Minute, 1, false, false, errReusedRefresh},
		{"days later", 3 * 24 * time.Hour, 1, false, false, errReusedRefresh},
		{"two rotations back", time.Hour, 2, false, false, errReusedRefresh},
		{"another client", time.Hour, 1, true, false, errInvalidRefresh},
		{"revoked grant", time.Hour, 1, false, true, errInvalidRefresh},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newOAuthFixture()
			client, first := f.connect(t)
			other, _ := f.register(t, domain.OAuthAuthNone, claudeRedirect)
			latest := first
			for range tt.rotations {
				_, tokens, err := f.svc.Refresh(context.Background(), domain.RefreshOAuthTokensCommand{ClientId: client.Key, RefreshToken: latest.RefreshToken})
				if err != nil {
					t.Fatalf("Refresh: %v", err)
				}
				latest = tokens
			}
			f.grants.grants[0].IsDeleted = tt.revoked
			f.clock = now.Add(tt.after)
			command := domain.RefreshOAuthTokensCommand{ClientId: client.Key, RefreshToken: first.RefreshToken}
			if tt.another {
				command.ClientId = other.Key
			}

			if _, refreshed, err := f.svc.Refresh(context.Background(), command); err != tt.want || refreshed.AccessToken != "" {
				t.Fatalf("Refresh with a used token = %+v, %v; want %v", refreshed, err, tt.want)
			}
			wantDeleted := tt.revoked || tt.want == errReusedRefresh
			if f.grants.grants[0].IsDeleted != wantDeleted {
				t.Fatalf("grant IsDeleted = %v, want %v", f.grants.grants[0].IsDeleted, wantDeleted)
			}
		})
	}
}

func TestRefreshOAuthTokens_Rejected(t *testing.T) {
	for _, tt := range []struct {
		name  string
		setup func(f *oauthFixture, other domain.OAuthClient, command *domain.RefreshOAuthTokensCommand)
		code  string
	}{
		{"expired", func(f *oauthFixture, _ domain.OAuthClient, _ *domain.RefreshOAuthTokensCommand) {
			f.clock = now.Add(30 * 24 * time.Hour)
		}, "invalid_grant"},
		{"revoked", func(f *oauthFixture, _ domain.OAuthClient, _ *domain.RefreshOAuthTokensCommand) {
			f.grants.grants[0].IsDeleted = true
		}, "invalid_grant"},
		{"another client", func(_ *oauthFixture, other domain.OAuthClient, command *domain.RefreshOAuthTokensCommand) {
			command.ClientId = other.Key
		}, "invalid_grant"},
		{"unknown token", func(_ *oauthFixture, _ domain.OAuthClient, command *domain.RefreshOAuthTokensCommand) {
			command.RefreshToken = "nope"
		}, "invalid_grant"},
		{"no token", func(_ *oauthFixture, _ domain.OAuthClient, command *domain.RefreshOAuthTokensCommand) {
			command.RefreshToken = ""
		}, "invalid_request"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newOAuthFixture()
			client, tokens := f.connect(t)
			other, _ := f.register(t, domain.OAuthAuthNone, claudeRedirect)
			command := domain.RefreshOAuthTokensCommand{ClientId: client.Key, RefreshToken: tokens.RefreshToken}
			tt.setup(f, other, &command)
			if _, refreshed, err := f.svc.Refresh(context.Background(), command); oauthErrorCode(err) != tt.code || refreshed.AccessToken != "" {
				t.Fatalf("Refresh = %+v, %v; want %s", refreshed, err, tt.code)
			}
		})
	}
}

func TestAuthenticateOAuthToken(t *testing.T) {
	recently := now.Add(-30 * time.Second)
	for _, tt := range []struct {
		name   string
		setup  func(grant *domain.OAuthGrant)
		token  string
		want   string
		marked bool
	}{
		{"never used", func(*domain.OAuthGrant) {}, "", "", true},
		{"used within a minute", func(g *domain.OAuthGrant) { g.LastUsedAt = &recently }, "", "", false},
		{"unknown", func(*domain.OAuthGrant) {}, "bcn_o_unknown", "invalid or expired token: unknown OAuth token", false},
		{"revoked", func(g *domain.OAuthGrant) { g.IsDeleted = true }, "", "invalid or expired token: OAuth grant was revoked", false},
		{"expired", func(g *domain.OAuthGrant) { g.AccessTokenExpiresAt = now }, "", "invalid or expired token: OAuth token is expired", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newOAuthFixture()
			_, tokens := f.connect(t)
			tt.setup(&f.grants.grants[0])
			token := tokens.AccessToken
			if tt.token != "" {
				token = tt.token
			}
			grant, err := f.svc.Authenticate(context.Background(), token)
			if tt.want != "" {
				if !errors.Is(err, domain.ErrInvalidToken) || err.Error() != tt.want {
					t.Fatalf("Authenticate err = %v, want %q", err, tt.want)
				}
			} else if err != nil || grant.UserId != 3 {
				t.Fatalf("Authenticate = %+v, %v; want user 3's grant", grant, err)
			}
			wantMarked := markedUse{id: 1, usedAt: now, lastUsedBefore: now.Add(-time.Minute)}
			if tt.marked != (len(f.grants.marked) == 1) || (tt.marked && f.grants.marked[0] != wantMarked) {
				t.Fatalf("marked = %+v, want marked %v", f.grants.marked, tt.marked)
			}
		})
	}
}

func TestOAuthGrants(t *testing.T) {
	f := newOAuthFixture()
	if _, err := f.svc.List(context.Background(), domain.ListOAuthGrantsQuery{UserId: 3}); err != nil || f.grants.listedUserId != 3 || !f.grants.listedAt.Equal(now) {
		t.Fatalf("List err = %v, user %d at %v; want user 3's live grants now", err, f.grants.listedUserId, f.grants.listedAt)
	}
	if err := f.svc.Revoke(context.Background(), domain.RevokeOAuthGrantCommand{UserId: 3, GrantId: 7}); err != nil || f.grants.revoked != [2]uint64{3, 7} {
		t.Fatalf("Revoke err = %v, args = %v", err, f.grants.revoked)
	}
	if err := f.svc.RevokeAll(context.Background(), 3); err != nil || f.grants.revokedAll != 3 {
		t.Fatalf("RevokeAll err = %v, user = %d", err, f.grants.revokedAll)
	}
}
