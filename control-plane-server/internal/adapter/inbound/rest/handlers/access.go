package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type ProjectAccessResponse struct {
	ProjectId  uint64          `json:"project_id"`
	Owner      bool            `json:"owner"`
	Roles      []string        `json:"roles"`
	Statements []StatementBody `json:"statements"`
}

type ActionResponse struct {
	Id           uint64              `json:"id"`
	Name         string              `json:"name"`
	Description  string              `json:"description"`
	ResourceType domain.ResourceType `json:"resource_type"`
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

func (h *AccessHandler) ListActions(c *echo.Context) error {
	actions, err := h.authorization.ListActions(c.Request().Context())
	if err != nil {
		return err
	}

	responses := make([]ActionResponse, 0, len(actions))
	for _, action := range actions {
		responses = append(responses, ActionResponse{
			Id:           action.Id,
			Name:         action.Name,
			Description:  action.Description,
			ResourceType: domain.ActionResourceTypes[action.Name],
		})
	}
	return c.JSON(http.StatusOK, Response{Data: responses})
}

func newProjectAccessResponse(access domain.Access) ProjectAccessResponse {
	statements := []StatementBody{}
	for _, document := range access.Documents {
		statements = append(statements, newPolicyDocumentBody(document).Statements...)
	}
	roles := access.Roles
	if roles == nil {
		roles = []string{}
	}
	return ProjectAccessResponse{ProjectId: access.ProjectId, Owner: access.Owner, Roles: roles, Statements: statements}
}
