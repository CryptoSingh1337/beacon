package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type ProjectAccessResponse struct {
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
}

type AccessHandler struct {
	authorization port.AuthorizationService
}

func NewAccessHandler(authorization port.AuthorizationService) *AccessHandler {
	return &AccessHandler{authorization: authorization}
}

func (h *AccessHandler) Get(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	projectId, err := IdParam(c, "projectId")
	if err != nil {
		return err
	}

	query := domain.GetProjectAccessQuery{UserId: user.Id, ProjectId: projectId}
	access, err := h.authorization.GetProjectAccess(c.Request().Context(), query)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: ProjectAccessResponse{Role: access.Role, Permissions: access.Permissions}})
}
