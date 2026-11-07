package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type RolloutConfigBody struct {
	Schema     string            `json:"schema"`
	Attribute  string            `json:"attribute"`
	Percentage *float64          `json:"percentage,omitempty"`
	Steps      []RolloutStepBody `json:"steps,omitempty"`
}

type RolloutStepBody struct {
	AfterMinutes uint64  `json:"after_minutes"`
	Percentage   float64 `json:"percentage"`
}

type CreateRolloutStrategyRequest struct {
	Name        string          `json:"name"`
	Description *string         `json:"description"`
	Type        string          `json:"type"`
	Config      json.RawMessage `json:"config"`
}

type UpdateRolloutStrategyRequest struct {
	Version     uint64          `json:"version"`
	Name        string          `json:"name"`
	Description *string         `json:"description"`
	Type        string          `json:"type"`
	Config      json.RawMessage `json:"config"`
}

type ListRolloutStrategiesRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type RolloutStrategyResponse struct {
	Id          uint64                     `json:"id"`
	ProjectId   uint64                     `json:"project_id"`
	Name        string                     `json:"name"`
	Description *string                    `json:"description"`
	Type        domain.RolloutStrategyType `json:"type"`
	Config      RolloutConfigBody          `json:"config"`
	Version     uint64                     `json:"version"`
	CreatedAt   time.Time                  `json:"created_at"`
	UpdatedAt   *time.Time                 `json:"updated_at"`
}

type RolloutStrategyHandler struct {
	strategies port.RolloutStrategyService
}

func NewRolloutStrategyHandler(strategies port.RolloutStrategyService) *RolloutStrategyHandler {
	return &RolloutStrategyHandler{strategies: strategies}
}

func (h *RolloutStrategyHandler) List(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}

	req := ListRolloutStrategiesRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	query := domain.ListRolloutStrategiesQuery{ProjectId: project.Id, Page: page}
	strategies, err := h.strategies.ListRolloutStrategies(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]RolloutStrategyResponse, 0, len(strategies.Items))
	for _, strategy := range strategies.Items {
		responses = append(responses, newRolloutStrategyResponse(strategy))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[RolloutStrategyResponse]{Items: responses, NextCursor: strategies.NextCursor}})
}

func (h *RolloutStrategyHandler) Create(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	var req CreateRolloutStrategyRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Name == "" || req.Type == "" || len(req.Config) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "name, type and config are required")
	}
	config, err := decodeRolloutConfig(req.Config)
	if err != nil {
		return err
	}

	command := domain.CreateRolloutStrategyCommand{
		UserId:      userId,
		ProjectId:   project.Id,
		Name:        req.Name,
		Description: req.Description,
		Type:        domain.RolloutStrategyType(req.Type),
		Config:      config,
	}
	strategy, err := h.strategies.CreateRolloutStrategy(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, Response{Data: newRolloutStrategyResponse(strategy)})
}

func (h *RolloutStrategyHandler) Update(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	strategyId, err := IdParam(c, "strategyId")
	if err != nil {
		return err
	}
	var req UpdateRolloutStrategyRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Version == 0 || req.Name == "" || req.Type == "" || len(req.Config) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "version, name, type and config are required")
	}
	config, err := decodeRolloutConfig(req.Config)
	if err != nil {
		return err
	}

	command := domain.UpdateRolloutStrategyCommand{
		UserId:      userId,
		ProjectId:   project.Id,
		StrategyId:  strategyId,
		Version:     req.Version,
		Name:        req.Name,
		Description: req.Description,
		Type:        domain.RolloutStrategyType(req.Type),
		Config:      config,
	}
	strategy, err := h.strategies.UpdateRolloutStrategy(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newRolloutStrategyResponse(strategy)})
}

func (h *RolloutStrategyHandler) Delete(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	strategyId, err := IdParam(c, "strategyId")
	if err != nil {
		return err
	}

	command := domain.DeleteRolloutStrategyCommand{UserId: userId, ProjectId: project.Id, StrategyId: strategyId}
	if err := h.strategies.DeleteRolloutStrategy(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func decodeRolloutConfig(raw json.RawMessage) (domain.RolloutConfig, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var body RolloutConfigBody
	if err := decoder.Decode(&body); err != nil {
		return domain.RolloutConfig{}, echo.NewHTTPError(http.StatusBadRequest, "invalid config: "+err.Error())
	}
	return newRolloutConfig(body), nil
}

func newRolloutConfig(body RolloutConfigBody) domain.RolloutConfig {
	var steps []domain.RolloutStep
	for _, step := range body.Steps {
		steps = append(steps, domain.RolloutStep{AfterMinutes: step.AfterMinutes, Percentage: step.Percentage})
	}
	return domain.RolloutConfig{Schema: body.Schema, Attribute: body.Attribute, Percentage: body.Percentage, Steps: steps}
}

func newRolloutConfigBody(config domain.RolloutConfig) RolloutConfigBody {
	var steps []RolloutStepBody
	for _, step := range config.Steps {
		steps = append(steps, RolloutStepBody{AfterMinutes: step.AfterMinutes, Percentage: step.Percentage})
	}
	return RolloutConfigBody{Schema: config.Schema, Attribute: config.Attribute, Percentage: config.Percentage, Steps: steps}
}

func newRolloutStrategyResponse(strategy domain.RolloutStrategy) RolloutStrategyResponse {
	return RolloutStrategyResponse{
		Id:          strategy.Id,
		ProjectId:   strategy.ProjectId,
		Name:        strategy.Name,
		Description: strategy.Description,
		Type:        strategy.Type,
		Config:      newRolloutConfigBody(strategy.Config),
		Version:     strategy.Version,
		CreatedAt:   strategy.CreatedAt,
		UpdatedAt:   strategy.UpdatedAt,
	}
}
