package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type ApiKeyRequest struct {
	Name      string     `json:"name"`
	ActionIds []uint64   `json:"action_ids"`
	ExpiresAt *time.Time `json:"expires_at"`
}

type ScopeResponse struct {
	ActionId uint64 `json:"action_id"`
	Action   string `json:"action"`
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

type ListApiKeysRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type ApiKeyHandler struct {
	apiKeys port.ApiKeyService
}

func NewApiKeyHandler(apiKeys port.ApiKeyService) *ApiKeyHandler {
	return &ApiKeyHandler{apiKeys: apiKeys}
}

func (h *ApiKeyHandler) Create(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	access, err := ContextAccess(c)
	if err != nil {
		return err
	}
	var req ApiKeyRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Name == "" || len(req.ActionIds) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "name and action_ids are required")
	}
	if err := checkBodyIds("action_ids", req.ActionIds...); err != nil {
		return err
	}

	command := domain.CreateApiKeyCommand{UserId: userId, ProjectId: project.Id, ProjectKey: project.Key, Access: access, Name: req.Name, ActionIds: req.ActionIds, ExpiresAt: req.ExpiresAt}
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

	req := ListApiKeysRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	apiKeys, err := h.apiKeys.ListApiKeys(c.Request().Context(), domain.ListApiKeysQuery{ProjectId: project.Id, Page: page})
	if err != nil {
		return err
	}

	responses := make([]ApiKeyResponse, 0, len(apiKeys.Items))
	for _, apiKey := range apiKeys.Items {
		responses = append(responses, newApiKeyResponse(apiKey))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[ApiKeyResponse]{Items: responses, NextCursor: apiKeys.NextCursor}})
}

func (h *ApiKeyHandler) Delete(c *echo.Context) error {
	userId, err := ContextUserId(c)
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

	command := domain.RevokeApiKeyCommand{UserId: userId, ProjectId: project.Id, ApiKeyId: apiKeyId}
	if err := h.apiKeys.RevokeApiKey(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func newApiKeyResponse(apiKey domain.ScopedApiKey) ApiKeyResponse {
	scopes := make([]ScopeResponse, 0, len(apiKey.Scopes))
	for _, scope := range apiKey.Scopes {
		scopes = append(scopes, ScopeResponse{ActionId: scope.ActionId, Action: scope.Action})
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
