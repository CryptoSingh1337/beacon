package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type UserApiKeyRequest struct {
	Name      string     `json:"name"`
	ExpiresAt *time.Time `json:"expires_at"`
}

type UserApiKeyResponse struct {
	Id         uint64     `json:"id"`
	Name       string     `json:"name"`
	KeyPrefix  string     `json:"key_prefix"`
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

type CreatedUserApiKeyResponse struct {
	UserApiKeyResponse
	Key string `json:"key"`
}

type UserApiKeyHandler struct {
	apiKeys port.UserApiKeyService
}

func NewUserApiKeyHandler(apiKeys port.UserApiKeyService) *UserApiKeyHandler {
	return &UserApiKeyHandler{apiKeys: apiKeys}
}

func (h *UserApiKeyHandler) Create(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	var req UserApiKeyRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody
	}
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}
	command := domain.CreateUserApiKeyCommand{UserId: user.Id, Name: req.Name, ExpiresAt: req.ExpiresAt}
	apiKey, key, err := h.apiKeys.CreateUserApiKey(c.Request().Context(), command)
	if err != nil {
		return err
	}
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.JSON(http.StatusCreated, Response{Data: CreatedUserApiKeyResponse{UserApiKeyResponse: newUserApiKeyResponse(apiKey), Key: key}})
}

func (h *UserApiKeyHandler) List(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	apiKeys, err := h.apiKeys.ListUserApiKeys(c.Request().Context(), domain.ListUserApiKeysQuery{UserId: user.Id})
	if err != nil {
		return err
	}
	responses := make([]UserApiKeyResponse, 0, len(apiKeys))
	for _, apiKey := range apiKeys {
		responses = append(responses, newUserApiKeyResponse(apiKey))
	}
	return c.JSON(http.StatusOK, Response{Data: responses})
}

func (h *UserApiKeyHandler) Delete(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	apiKeyId, err := IdParam(c, "apiKeyId")
	if err != nil {
		return err
	}
	if err := h.apiKeys.RevokeUserApiKey(c.Request().Context(), domain.RevokeUserApiKeyCommand{UserId: user.Id, ApiKeyId: apiKeyId}); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, Response{})
}

func newUserApiKeyResponse(apiKey domain.UserApiKey) UserApiKeyResponse {
	return UserApiKeyResponse{
		Id:         apiKey.Id,
		Name:       apiKey.Name,
		KeyPrefix:  apiKey.KeyPrefix,
		LastUsedAt: apiKey.LastUsedAt,
		ExpiresAt:  apiKey.ExpiresAt,
		CreatedAt:  apiKey.CreatedAt,
	}
}
