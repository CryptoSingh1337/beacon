package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type InvitationRequest struct {
	Email  string `json:"email"`
	RoleId uint64 `json:"role_id"`
}

type AcceptInvitationRequest struct {
	Token string `json:"token"`
}

type InvitationResponse struct {
	Id        uint64    `json:"id"`
	ProjectId uint64    `json:"project_id"`
	Email     string    `json:"email"`
	RoleId    uint64    `json:"role_id"`
	Role      string    `json:"role"`
	InvitedBy string    `json:"invited_by"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type InviteResponse struct {
	InvitationResponse
	EmailSent bool `json:"email_sent"`
}

type ListInvitationsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type ListInvitationRolesRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type InvitationHandler struct {
	invitations port.InvitationService
}

func NewInvitationHandler(invitations port.InvitationService) *InvitationHandler {
	return &InvitationHandler{invitations: invitations}
}

func (h *InvitationHandler) Create(c *echo.Context) error {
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
	var req InvitationRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Email == "" || req.RoleId == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "email and role_id are required")
	}
	if err := checkBodyIds("role_id", req.RoleId); err != nil {
		return err
	}

	command := domain.InviteMemberCommand{UserId: userId, ProjectId: project.Id, Access: access, Email: req.Email, RoleId: req.RoleId}
	invitation, emailSent, err := h.invitations.InviteMember(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, Response{Data: InviteResponse{InvitationResponse: newInvitationResponse(invitation), EmailSent: emailSent}})
}

func (h *InvitationHandler) List(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}

	req := ListInvitationsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	invitations, err := h.invitations.ListInvitations(c.Request().Context(), domain.ListInvitationsQuery{ProjectId: project.Id, Page: page})
	if err != nil {
		return err
	}

	responses := make([]InvitationResponse, 0, len(invitations.Items))
	for _, invitation := range invitations.Items {
		responses = append(responses, newInvitationResponse(invitation))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[InvitationResponse]{Items: responses, NextCursor: invitations.NextCursor}})
}

func (h *InvitationHandler) ListRoles(c *echo.Context) error {
	access, err := ContextAccess(c)
	if err != nil {
		return err
	}

	req := ListInvitationRolesRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	roles, err := h.invitations.ListInvitationRoles(c.Request().Context(), domain.ListInvitationRolesQuery{Access: access, Page: page})
	if err != nil {
		return err
	}

	responses := make([]RoleResponse, 0, len(roles.Items))
	for _, role := range roles.Items {
		responses = append(responses, newRoleResponse(role))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[RoleResponse]{Items: responses, NextCursor: roles.NextCursor}})
}

func (h *InvitationHandler) Delete(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	invitationId, err := IdParam(c, "invitationId")
	if err != nil {
		return err
	}

	command := domain.RevokeInvitationCommand{UserId: userId, ProjectId: project.Id, InvitationId: invitationId}
	if err := h.invitations.RevokeInvitation(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func (h *InvitationHandler) Accept(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	var req AcceptInvitationRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Token == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "token is required")
	}

	command := domain.AcceptInvitationCommand{UserId: user.Id, Name: user.Name, Email: user.Email, Token: req.Token}
	project, err := h.invitations.AcceptInvitation(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newProjectResponse(project)})
}

func newInvitationResponse(invitation domain.PendingInvitation) InvitationResponse {
	return InvitationResponse{
		Id:        invitation.Id,
		ProjectId: invitation.ProjectId,
		Email:     invitation.Email,
		RoleId:    invitation.RoleId,
		Role:      invitation.Role,
		InvitedBy: invitation.InvitedBy,
		ExpiresAt: invitation.ExpiresAt,
		CreatedAt: invitation.CreatedAt,
	}
}
