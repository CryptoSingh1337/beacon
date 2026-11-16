package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type SdkTokensResponse struct {
	ConnectionToken   string    `json:"connection_token"`
	SubscriptionToken string    `json:"subscription_token"`
	Channel           string    `json:"channel"`
	ExpiresAt         time.Time `json:"expires_at"`
}

type SdkStateResponse struct {
	Offset uint64            `json:"offset"`
	Epoch  string            `json:"epoch"`
	Flags  []SdkFlagResponse `json:"flags"`
}

type SdkFlagResponse struct {
	Key       string           `json:"key"`
	Type      domain.FlagType  `json:"type"`
	Enabled   bool             `json:"enabled"`
	Rules     []FlagRuleBody   `json:"rules"`
	Rollout   *FlagRolloutBody `json:"rollout"`
	StartsAt  time.Time        `json:"starts_at"`
	EndsAt    *time.Time       `json:"ends_at"`
	Version   uint64           `json:"version"`
	UpdatedAt *time.Time       `json:"updated_at"`
}

type SdkHandler struct {
	sdk port.SdkService
}

func NewSdkHandler(sdk port.SdkService) *SdkHandler {
	return &SdkHandler{sdk: sdk}
}

func (h *SdkHandler) IssueTokens(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}
	query := domain.GetSdkTokensQuery{ProjectKey: project.Key, EnvironmentKey: environment.Key}
	if apiKey, ok := ContextApiKey(c); ok {
		query.ApiKeyId = apiKey.Id
	} else {
		user, err := ContextUser(c)
		if err != nil {
			return err
		}
		query.UserId = user.Id
	}

	tokens, err := h.sdk.GetSdkTokens(c.Request().Context(), query)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: SdkTokensResponse{
		ConnectionToken:   tokens.ConnectionToken,
		SubscriptionToken: tokens.SubscriptionToken,
		Channel:           tokens.Channel,
		ExpiresAt:         tokens.ExpiresAt,
	}})
}

func (h *SdkHandler) GetState(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}

	query := domain.GetSdkStateQuery{ProjectKey: project.Key, EnvironmentKey: environment.Key, EnvironmentId: environment.Id}
	state, err := h.sdk.GetSdkState(c.Request().Context(), query)
	if err != nil {
		return err
	}

	flags := make([]SdkFlagResponse, 0, len(state.Flags))
	for _, flag := range state.Flags {
		flags = append(flags, newSdkFlagResponse(flag))
	}
	return c.JSON(http.StatusOK, Response{Data: SdkStateResponse{Offset: state.Position.Offset, Epoch: state.Position.Epoch, Flags: flags}})
}

func newSdkFlagResponse(flag domain.Flag) SdkFlagResponse {
	return SdkFlagResponse{
		Key:       flag.Key,
		Type:      flag.Type,
		Enabled:   flag.Enabled,
		Rules:     newFlagRuleBodies(flag.Rules),
		Rollout:   newFlagRolloutBody(flag.Rollout),
		StartsAt:  flag.StartsAt,
		EndsAt:    flag.EndsAt,
		Version:   flag.Version,
		UpdatedAt: flag.UpdatedAt,
	}
}
