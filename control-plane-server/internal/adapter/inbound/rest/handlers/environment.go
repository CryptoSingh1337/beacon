package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type CreateEnvironmentRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type UpdateEnvironmentRequest struct {
	Version     uint64  `json:"version"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type SetEnvironmentProtectionRequest struct {
	EnvironmentId uint64 `json:"environment_id"`
	Protected     *bool  `json:"protected"`
}

type EnvironmentResponse struct {
	Id          uint64     `json:"id"`
	ProjectId   uint64     `json:"project_id"`
	Key         string     `json:"key"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	Protected   bool       `json:"protected"`
	Version     uint64     `json:"version"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}

type ListEnvironmentsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type EnvironmentHandler struct {
	environments port.EnvironmentService
}

func NewEnvironmentHandler(environments port.EnvironmentService) *EnvironmentHandler {
	return &EnvironmentHandler{environments: environments}
}

func (h *EnvironmentHandler) Create(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	var req CreateEnvironmentRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}

	command := domain.CreateEnvironmentCommand{UserId: userId, ProjectId: project.Id, Name: req.Name, Description: req.Description}
	environment, err := h.environments.CreateEnvironment(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, Response{Data: newEnvironmentResponse(environment)})
}

func (h *EnvironmentHandler) List(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}

	req := ListEnvironmentsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	environments, err := h.environments.ListEnvironments(c.Request().Context(), domain.ListEnvironmentsQuery{ProjectId: project.Id, Page: page})
	if err != nil {
		return err
	}

	responses := make([]EnvironmentResponse, 0, len(environments.Items))
	for _, environment := range environments.Items {
		responses = append(responses, newEnvironmentResponse(environment))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[EnvironmentResponse]{Items: responses, NextCursor: environments.NextCursor}})
}

func (h *EnvironmentHandler) Update(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}
	var req UpdateEnvironmentRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Version == 0 || req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "version and name are required")
	}

	command := domain.UpdateEnvironmentCommand{
		UserId:        userId,
		ProjectId:     project.Id,
		EnvironmentId: environment.Id,
		Version:       req.Version,
		Name:          req.Name,
		Description:   req.Description,
	}
	updated, err := h.environments.UpdateEnvironment(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newEnvironmentResponse(updated)})
}

func (h *EnvironmentHandler) SetProtection(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	var req SetEnvironmentProtectionRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.EnvironmentId == 0 || req.Protected == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "environment_id and protected are required")
	}
	if err := checkBodyIds("environment_id", req.EnvironmentId); err != nil {
		return err
	}

	command := domain.SetEnvironmentProtectionCommand{UserId: userId, ProjectId: project.Id, EnvironmentId: req.EnvironmentId, Protected: *req.Protected}
	environment, err := h.environments.SetEnvironmentProtection(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newEnvironmentResponse(environment)})
}

func (h *EnvironmentHandler) Delete(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}

	command := domain.DeleteEnvironmentCommand{UserId: userId, ProjectId: project.Id, EnvironmentId: environment.Id}
	if err := h.environments.DeleteEnvironment(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func ContextEnvironment(c *echo.Context) (domain.Environment, error) {
	environment, ok := c.Get("environment").(domain.Environment)
	if !ok {
		return domain.Environment{}, domain.ErrNotFound
	}
	return environment, nil
}

func newEnvironmentResponse(environment domain.Environment) EnvironmentResponse {
	return EnvironmentResponse{
		Id:          environment.Id,
		ProjectId:   environment.ProjectId,
		Key:         environment.Key,
		Name:        environment.Name,
		Description: environment.Description,
		Protected:   environment.Protected,
		Version:     environment.Version,
		CreatedAt:   environment.CreatedAt,
		UpdatedAt:   environment.UpdatedAt,
	}
}
