package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type ProjectAccessResponse struct {
	ProjectId    uint64                      `json:"project_id"`
	Role         string                      `json:"role"`
	Permissions  []string                    `json:"permissions"`
	Environments []EnvironmentAccessResponse `json:"environments"`
}

type EnvironmentAccessResponse struct {
	EnvironmentId uint64   `json:"environment_id"`
	Role          string   `json:"role"`
	Permissions   []string `json:"permissions"`
}

type PermissionResponse struct {
	Id          uint64             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	SubjectType domain.SubjectType `json:"subject_type"`
}

type AccessHandler struct {
	authorization port.AuthorizationService
}

func NewAccessHandler(authorization port.AuthorizationService) *AccessHandler {
	return &AccessHandler{authorization: authorization}
}

func (h *AccessHandler) List(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}

	accesses, err := h.authorization.ListProjectAccess(c.Request().Context(), domain.ListProjectAccessQuery{UserId: user.Id})
	if err != nil {
		return err
	}

	responses := make([]ProjectAccessResponse, 0, len(accesses))
	for _, access := range accesses {
		responses = append(responses, newProjectAccessResponse(access))
	}
	return c.JSON(http.StatusOK, Response{Data: responses})
}

func (h *AccessHandler) Get(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}

	query := domain.GetProjectAccessQuery{UserId: user.Id, ProjectId: project.Id}
	access, err := h.authorization.GetProjectAccess(c.Request().Context(), query)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newProjectAccessResponse(access)})
}

func (h *AccessHandler) ListPermissions(c *echo.Context) error {
	permissions, err := h.authorization.ListPermissions(c.Request().Context())
	if err != nil {
		return err
	}

	responses := make([]PermissionResponse, 0, len(permissions))
	for _, permission := range permissions {
		responses = append(responses, PermissionResponse{
			Id:          permission.Id,
			Name:        permission.Name,
			Description: permission.Description,
			SubjectType: domain.PermissionSubjectType(permission.Name),
		})
	}
	return c.JSON(http.StatusOK, Response{Data: responses})
}

func newProjectAccessResponse(access domain.ProjectAccess) ProjectAccessResponse {
	environments := make([]EnvironmentAccessResponse, 0, len(access.Environments))
	for _, environment := range access.Environments {
		environments = append(environments, EnvironmentAccessResponse{EnvironmentId: environment.EnvironmentId, Role: environment.Role, Permissions: environment.Permissions})
	}
	return ProjectAccessResponse{ProjectId: access.ProjectId, Role: access.Role, Permissions: access.Permissions, Environments: environments}
}
