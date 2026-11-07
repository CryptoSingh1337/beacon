package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type CreateRoleRequest struct {
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	PolicyIds   []uint64 `json:"policy_ids"`
}

type UpdateRoleRequest struct {
	Version     uint64   `json:"version"`
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	PolicyIds   []uint64 `json:"policy_ids"`
}

type PolicyRefResponse struct {
	Id   uint64 `json:"id"`
	Name string `json:"name"`
}

type RoleResponse struct {
	Id          uint64              `json:"id"`
	ProjectId   *uint64             `json:"project_id"`
	Name        string              `json:"name"`
	Description *string             `json:"description"`
	Policies    []PolicyRefResponse `json:"policies"`
	Version     uint64              `json:"version"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   *time.Time          `json:"updated_at"`
}

type ListRolesRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type RoleHandler struct {
	roles port.RoleService
}

func NewRoleHandler(roles port.RoleService) *RoleHandler {
	return &RoleHandler{roles: roles}
}

func (h *RoleHandler) List(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}

	req := ListRolesRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	roles, err := h.roles.ListRoles(c.Request().Context(), domain.ListRolesQuery{ProjectId: project.Id, Page: page})
	if err != nil {
		return err
	}

	responses := make([]RoleResponse, 0, len(roles.Items))
	for _, role := range roles.Items {
		responses = append(responses, newRoleResponse(role))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[RoleResponse]{Items: responses, NextCursor: roles.NextCursor}})
}

func (h *RoleHandler) Create(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	var req CreateRoleRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}
	if err := checkBodyIds("policy_ids", req.PolicyIds...); err != nil {
		return err
	}

	command := domain.CreateRoleCommand{UserId: userId, ProjectId: project.Id, Name: req.Name, Description: req.Description, PolicyIds: req.PolicyIds}
	role, err := h.roles.CreateRole(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, Response{Data: newRoleResponse(role)})
}

func (h *RoleHandler) Update(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	roleId, err := IdParam(c, "roleId")
	if err != nil {
		return err
	}
	var req UpdateRoleRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Version == 0 || req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "version and name are required")
	}
	if err := checkBodyIds("policy_ids", req.PolicyIds...); err != nil {
		return err
	}

	command := domain.UpdateRoleCommand{UserId: userId, ProjectId: project.Id, RoleId: roleId, Version: req.Version, Name: req.Name, Description: req.Description, PolicyIds: req.PolicyIds}
	role, err := h.roles.UpdateRole(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newRoleResponse(role)})
}

func (h *RoleHandler) Delete(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	roleId, err := IdParam(c, "roleId")
	if err != nil {
		return err
	}

	command := domain.DeleteRoleCommand{UserId: userId, ProjectId: project.Id, RoleId: roleId}
	if err := h.roles.DeleteRole(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func newRoleResponse(role domain.RoleWithPolicies) RoleResponse {
	policies := make([]PolicyRefResponse, 0, len(role.Policies))
	for _, policy := range role.Policies {
		policies = append(policies, PolicyRefResponse{Id: policy.Id, Name: policy.Name})
	}
	return RoleResponse{
		Id:          role.Id,
		ProjectId:   role.ProjectId,
		Name:        role.Name,
		Description: role.Description,
		Policies:    policies,
		Version:     role.Version,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}
}
