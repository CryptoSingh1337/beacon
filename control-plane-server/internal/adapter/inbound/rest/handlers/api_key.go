package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type ApiKeyRequest struct {
	Name          string     `json:"name"`
	PermissionIds []uint64   `json:"permission_ids"`
	ExpiresAt     *time.Time `json:"expires_at"`
}

type ScopeResponse struct {
	PermissionId uint64 `json:"permission_id"`
	Permission   string `json:"permission"`
}

type ApiKeyResponse struct {
	Id         uint64          `json:"id"`
	ProjectId  uint64          `json:"project_id"`
	Name       string          `json:"name"`
	KeyPrefix  string          `json:"key_prefix"`
	Scopes     []ScopeResponse `json:"scopes"`
	CreatedBy  string          `json:"created_by"`
	LastUsedAt *time.Time      `json:"last_used_at"`
	ExpiresAt  *time.Time      `json:"expires_at"`
	CreatedAt  time.Time       `json:"created_at"`
}

type CreatedApiKeyResponse struct {
	ApiKeyResponse
	Key string `json:"key"`
}

type ApiKeyHandler struct {
	apiKeys port.ApiKeyService
}

func NewApiKeyHandler(apiKeys port.ApiKeyService) *ApiKeyHandler {
	return &ApiKeyHandler{apiKeys: apiKeys}
}

func (h *ApiKeyHandler) Create(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	var req ApiKeyRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody
	}
	if req.Name == "" || len(req.PermissionIds) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "name and permission_ids are required")
	}

	command := domain.CreateApiKeyCommand{UserId: user.Id, ProjectId: project.Id, Name: req.Name, PermissionIds: req.PermissionIds, ExpiresAt: req.ExpiresAt}
	apiKey, key, err := h.apiKeys.CreateApiKey(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, Response{Data: CreatedApiKeyResponse{ApiKeyResponse: newApiKeyResponse(apiKey), Key: key}})
}

func (h *ApiKeyHandler) List(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}

	apiKeys, err := h.apiKeys.ListApiKeys(c.Request().Context(), domain.ListApiKeysQuery{ProjectId: project.Id})
	if err != nil {
		return err
	}

	responses := make([]ApiKeyResponse, 0, len(apiKeys))
	for _, apiKey := range apiKeys {
		responses = append(responses, newApiKeyResponse(apiKey))
	}
	return c.JSON(http.StatusOK, Response{Data: responses})
}

func (h *ApiKeyHandler) Delete(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	apiKeyId, err := IdParam(c, "apiKeyId")
	if err != nil {
		return err
	}

	command := domain.RevokeApiKeyCommand{UserId: user.Id, ProjectId: project.Id, ApiKeyId: apiKeyId}
	if err := h.apiKeys.RevokeApiKey(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func newApiKeyResponse(apiKey domain.ScopedApiKey) ApiKeyResponse {
	scopes := make([]ScopeResponse, 0, len(apiKey.Scopes))
	for _, scope := range apiKey.Scopes {
		scopes = append(scopes, ScopeResponse{PermissionId: scope.PermissionId, Permission: scope.Permission})
	}
	return ApiKeyResponse{
		Id:         apiKey.Id,
		ProjectId:  apiKey.ProjectId,
		Name:       apiKey.Name,
		KeyPrefix:  apiKey.KeyPrefix,
		Scopes:     scopes,
		CreatedBy:  apiKey.CreatedBy,
		LastUsedAt: apiKey.LastUsedAt,
		ExpiresAt:  apiKey.ExpiresAt,
		CreatedAt:  apiKey.CreatedAt,
	}
}
