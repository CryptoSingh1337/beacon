package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const mcpPath = "/mcp"

type OAuthServer struct {
	PublicUrl    string
	AuthorizeUrl string
}

func (s OAuthServer) Resource() string {
	return s.PublicUrl + mcpPath
}

func (s OAuthServer) ResourceMetadataUrl() string {
	return s.PublicUrl + "/.well-known/oauth-protected-resource" + mcpPath
}

func (s OAuthServer) accepts(resource string) bool {
	return resource == "" || strings.TrimSuffix(resource, "/") == s.Resource()
}

type ProtectedResourceResponse struct {
	Resource               string   `json:"resource"`
	AuthorizationServers   []string `json:"authorization_servers"`
	ScopesSupported        []string `json:"scopes_supported"`
	BearerMethodsSupported []string `json:"bearer_methods_supported"`
	ResourceName           string   `json:"resource_name"`
}

type AuthorizationServerResponse struct {
	Issuer                            string   `json:"issuer"`
	AuthorizationEndpoint             string   `json:"authorization_endpoint"`
	TokenEndpoint                     string   `json:"token_endpoint"`
	RegistrationEndpoint              string   `json:"registration_endpoint"`
	ScopesSupported                   []string `json:"scopes_supported"`
	ResponseTypesSupported            []string `json:"response_types_supported"`
	GrantTypesSupported               []string `json:"grant_types_supported"`
	TokenEndpointAuthMethodsSupported []string `json:"token_endpoint_auth_methods_supported"`
	CodeChallengeMethodsSupported     []string `json:"code_challenge_methods_supported"`
}

type RegisterOAuthClientRequest struct {
	ClientName              string   `json:"client_name"`
	RedirectUris            []string `json:"redirect_uris"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
}

type RegisteredOAuthClientResponse struct {
	ClientId                string   `json:"client_id"`
	ClientIdIssuedAt        int64    `json:"client_id_issued_at"`
	ClientSecret            string   `json:"client_secret,omitempty"`
	ClientSecretExpiresAt   *int64   `json:"client_secret_expires_at,omitempty"`
	ClientName              string   `json:"client_name"`
	RedirectUris            []string `json:"redirect_uris"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
}

type OAuthTokenRequest struct {
	GrantType    string `form:"grant_type" json:"grant_type"`
	Code         string `form:"code" json:"code"`
	RedirectUri  string `form:"redirect_uri" json:"redirect_uri"`
	CodeVerifier string `form:"code_verifier" json:"code_verifier"`
	RefreshToken string `form:"refresh_token" json:"refresh_token"`
	ClientId     string `form:"client_id" json:"client_id"`
	ClientSecret string `form:"client_secret" json:"client_secret"`
	Resource     string `form:"resource" json:"resource"`
}

type OAuthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

type CheckOAuthAuthorizationRequest struct {
	ClientId            string `query:"client_id"`
	RedirectUri         string `query:"redirect_uri"`
	ResponseType        string `query:"response_type"`
	CodeChallenge       string `query:"code_challenge"`
	CodeChallengeMethod string `query:"code_challenge_method"`
	Resource            string `query:"resource"`
}

type OAuthAuthorizationResponse struct {
	ClientId    string `json:"client_id"`
	ClientName  string `json:"client_name"`
	RedirectUri string `json:"redirect_uri"`
}

type AuthorizeOAuthClientRequest struct {
	ClientId            string `json:"client_id"`
	RedirectUri         string `json:"redirect_uri"`
	ResponseType        string `json:"response_type"`
	CodeChallenge       string `json:"code_challenge"`
	CodeChallengeMethod string `json:"code_challenge_method"`
	State               string `json:"state"`
	Resource            string `json:"resource"`
}

type AuthorizedOAuthClientResponse struct {
	RedirectTo string `json:"redirect_to"`
}

type ListOAuthGrantsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type OAuthGrantResponse struct {
	Id          uint64     `json:"id"`
	ClientId    string     `json:"client_id"`
	ClientName  string     `json:"client_name"`
	RedirectUri string     `json:"redirect_uri"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

type OAuthHandler struct {
	oauth  port.OAuthService
	server OAuthServer
}

func NewOAuthHandler(oauth port.OAuthService, server OAuthServer) *OAuthHandler {
	return &OAuthHandler{oauth: oauth, server: server}
}

func (h *OAuthHandler) ProtectedResource(c *echo.Context) error {
	return c.JSON(http.StatusOK, ProtectedResourceResponse{
		Resource:               h.server.Resource(),
		AuthorizationServers:   []string{h.server.PublicUrl},
		ScopesSupported:        []string{domain.OAuthScope},
		BearerMethodsSupported: []string{"header"},
		ResourceName:           "Beacon",
	})
}

func (h *OAuthHandler) AuthorizationServer(c *echo.Context) error {
	return c.JSON(http.StatusOK, AuthorizationServerResponse{
		Issuer:                            h.server.PublicUrl,
		AuthorizationEndpoint:             h.server.AuthorizeUrl,
		TokenEndpoint:                     h.server.PublicUrl + "/oauth/token",
		RegistrationEndpoint:              h.server.PublicUrl + "/oauth/register",
		ScopesSupported:                   []string{domain.OAuthScope},
		ResponseTypesSupported:            []string{domain.OAuthResponseTypeCode},
		GrantTypesSupported:               []string{domain.OAuthGrantAuthorizationCode, domain.OAuthGrantRefreshToken},
		TokenEndpointAuthMethodsSupported: []string{domain.OAuthAuthNone, domain.OAuthAuthClientSecretPost, domain.OAuthAuthClientSecretBasic},
		CodeChallengeMethodsSupported:     []string{domain.OAuthCodeChallengeS256},
	})
}

func (h *OAuthHandler) Register(c *echo.Context) error {
	var req RegisterOAuthClientRequest
	if err := c.Bind(&req); err != nil {
		return fmt.Errorf("%w: %w", domain.OAuthError{Code: domain.OAuthInvalidClientMetadata, Description: "invalid request body"}, err)
	}
	command := domain.RegisterOAuthClientCommand{
		Name:                    req.ClientName,
		RedirectUris:            req.RedirectUris,
		GrantTypes:              req.GrantTypes,
		ResponseTypes:           req.ResponseTypes,
		TokenEndpointAuthMethod: req.TokenEndpointAuthMethod,
	}
	client, secret, err := h.oauth.RegisterOAuthClient(c.Request().Context(), command)
	if err != nil {
		return err
	}
	response := RegisteredOAuthClientResponse{
		ClientId:                client.Key,
		ClientIdIssuedAt:        client.CreatedAt.Unix(),
		ClientName:              client.Name,
		RedirectUris:            client.RedirectUris,
		GrantTypes:              []string{domain.OAuthGrantAuthorizationCode, domain.OAuthGrantRefreshToken},
		ResponseTypes:           []string{domain.OAuthResponseTypeCode},
		TokenEndpointAuthMethod: client.TokenEndpointAuthMethod,
	}
	if secret != "" {
		never := int64(0)
		response.ClientSecret = secret
		response.ClientSecretExpiresAt = &never
	}
	return c.JSON(http.StatusCreated, response)
}

func (h *OAuthHandler) Token(c *echo.Context) error {
	var req OAuthTokenRequest
	if err := c.Bind(&req); err != nil {
		return fmt.Errorf("%w: %w", domain.OAuthError{Code: domain.OAuthInvalidRequest, Description: "invalid request body"}, err)
	}
	if clientId, clientSecret, ok := c.Request().BasicAuth(); ok {
		req.ClientId, req.ClientSecret = clientId, clientSecret
	}
	if !h.server.accepts(req.Resource) {
		return domain.OAuthError{Code: domain.OAuthInvalidTarget, Description: "resource must be " + h.server.Resource()}
	}
	ctx := c.Request().Context()
	var tokens domain.OAuthTokens
	var err error
	switch req.GrantType {
	case domain.OAuthGrantAuthorizationCode:
		tokens, err = h.oauth.ExchangeOAuthCode(ctx, domain.ExchangeOAuthCodeCommand{
			ClientId:     req.ClientId,
			ClientSecret: req.ClientSecret,
			Code:         req.Code,
			RedirectUri:  req.RedirectUri,
			CodeVerifier: req.CodeVerifier,
		})
	case domain.OAuthGrantRefreshToken:
		tokens, err = h.oauth.RefreshOAuthTokens(ctx, domain.RefreshOAuthTokensCommand{
			ClientId:     req.ClientId,
			ClientSecret: req.ClientSecret,
			RefreshToken: req.RefreshToken,
		})
	case "":
		return domain.OAuthError{Code: domain.OAuthInvalidRequest, Description: "grant_type is required"}
	default:
		return domain.OAuthError{Code: domain.OAuthUnsupportedGrantType, Description: "grant_type must be authorization_code or refresh_token"}
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, OAuthTokenResponse{
		AccessToken:  tokens.AccessToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(tokens.ExpiresIn.Seconds()),
		RefreshToken: tokens.RefreshToken,
		Scope:        domain.OAuthScope,
	})
}

func (h *OAuthHandler) CheckAuthorization(c *echo.Context) error {
	var req CheckOAuthAuthorizationRequest
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if !h.server.accepts(req.Resource) {
		return fmt.Errorf("%w: resource must be %s", domain.ErrInvalidInput, h.server.Resource())
	}
	client, err := h.oauth.CheckOAuthAuthorization(c.Request().Context(), domain.CheckOAuthAuthorizationQuery{
		ClientId:            req.ClientId,
		RedirectUri:         req.RedirectUri,
		ResponseType:        req.ResponseType,
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, Response{Data: OAuthAuthorizationResponse{ClientId: client.Key, ClientName: client.Name, RedirectUri: req.RedirectUri}})
}

func (h *OAuthHandler) Authorize(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	var req AuthorizeOAuthClientRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if !h.server.accepts(req.Resource) {
		return fmt.Errorf("%w: resource must be %s", domain.ErrInvalidInput, h.server.Resource())
	}
	code, err := h.oauth.AuthorizeOAuthClient(c.Request().Context(), domain.AuthorizeOAuthClientCommand{
		UserId: user.Id,
		CheckOAuthAuthorizationQuery: domain.CheckOAuthAuthorizationQuery{
			ClientId:            req.ClientId,
			RedirectUri:         req.RedirectUri,
			ResponseType:        req.ResponseType,
			CodeChallenge:       req.CodeChallenge,
			CodeChallengeMethod: req.CodeChallengeMethod,
		},
	})
	if err != nil {
		return err
	}
	redirectTo, err := url.Parse(req.RedirectUri)
	if err != nil {
		return err
	}
	query := redirectTo.Query()
	query.Set("code", code)
	if req.State != "" {
		query.Set("state", req.State)
	}
	redirectTo.RawQuery = query.Encode()
	return c.JSON(http.StatusOK, Response{Data: AuthorizedOAuthClientResponse{RedirectTo: redirectTo.String()}})
}

func (h *OAuthHandler) ListGrants(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	req := ListOAuthGrantsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	grants, err := h.oauth.ListOAuthGrants(c.Request().Context(), domain.ListOAuthGrantsQuery{UserId: user.Id, Page: page})
	if err != nil {
		return err
	}
	responses := make([]OAuthGrantResponse, 0, len(grants.Items))
	for _, grant := range grants.Items {
		responses = append(responses, OAuthGrantResponse{
			Id:          grant.Id,
			ClientId:    grant.ClientKey,
			ClientName:  grant.ClientName,
			RedirectUri: grant.RedirectUri,
			LastUsedAt:  grant.LastUsedAt,
			CreatedAt:   grant.CreatedAt,
		})
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[OAuthGrantResponse]{Items: responses, NextCursor: grants.NextCursor}})
}

func (h *OAuthHandler) RevokeGrant(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	grantId, err := IdParam(c, "grantId")
	if err != nil {
		return err
	}
	if err := h.oauth.RevokeOAuthGrant(c.Request().Context(), domain.RevokeOAuthGrantCommand{UserId: user.Id, GrantId: grantId}); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, Response{})
}
