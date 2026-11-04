package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type OrganizationInvitationRequest struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

type AcceptOrganizationInvitationRequest struct {
	Token string `json:"token"`
}

type OrganizationInvitationResponse struct {
	Id             uint64                  `json:"id"`
	OrganizationId uint64                  `json:"organization_id"`
	Email          string                  `json:"email"`
	Role           domain.OrganizationRole `json:"role"`
	InvitedBy      string                  `json:"invited_by"`
	ExpiresAt      time.Time               `json:"expires_at"`
	CreatedAt      time.Time               `json:"created_at"`
}

type OrganizationInviteResponse struct {
	OrganizationInvitationResponse
	EmailSent bool `json:"email_sent"`
}

type ListOrganizationInvitationsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type OrganizationInvitationHandler struct {
	invitations port.OrganizationInvitationService
}

func NewOrganizationInvitationHandler(invitations port.OrganizationInvitationService) *OrganizationInvitationHandler {
	return &OrganizationInvitationHandler{invitations: invitations}
}

func (h *OrganizationInvitationHandler) Create(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	organization, err := ContextOrganization(c)
	if err != nil {
		return err
	}
	var req OrganizationInvitationRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Email == "" || req.Role == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "email and role are required")
	}

	command := domain.InviteOrganizationMemberCommand{UserId: user.Id, OrganizationId: organization.Id, Email: req.Email, Role: domain.OrganizationRole(req.Role)}
	invitation, emailSent, err := h.invitations.InviteOrganizationMember(c.Request().Context(), command)
	if err != nil {
		return err
	}

	response := OrganizationInviteResponse{OrganizationInvitationResponse: newOrganizationInvitationResponse(invitation), EmailSent: emailSent}
	return c.JSON(http.StatusCreated, Response{Data: response})
}

func (h *OrganizationInvitationHandler) List(c *echo.Context) error {
	organization, err := ContextOrganization(c)
	if err != nil {
		return err
	}

	req := ListOrganizationInvitationsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	query := domain.ListOrganizationInvitationsQuery{OrganizationId: organization.Id, Page: page}
	invitations, err := h.invitations.ListOrganizationInvitations(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]OrganizationInvitationResponse, 0, len(invitations.Items))
	for _, invitation := range invitations.Items {
		responses = append(responses, newOrganizationInvitationResponse(invitation))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[OrganizationInvitationResponse]{Items: responses, NextCursor: invitations.NextCursor}})
}

func (h *OrganizationInvitationHandler) Delete(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	organization, err := ContextOrganization(c)
	if err != nil {
		return err
	}
	invitationId, err := IdParam(c, "invitationId")
	if err != nil {
		return err
	}

	command := domain.RevokeOrganizationInvitationCommand{UserId: user.Id, OrganizationId: organization.Id, InvitationId: invitationId}
	if err := h.invitations.RevokeOrganizationInvitation(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func (h *OrganizationInvitationHandler) Accept(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	var req AcceptOrganizationInvitationRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Token == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "token is required")
	}

	command := domain.AcceptOrganizationInvitationCommand{UserId: user.Id, Name: user.Name, Email: user.Email, Token: req.Token}
	organization, err := h.invitations.AcceptOrganizationInvitation(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newOrganizationResponse(organization)})
}

func newOrganizationInvitationResponse(invitation domain.PendingOrganizationInvitation) OrganizationInvitationResponse {
	return OrganizationInvitationResponse{
		Id:             invitation.Id,
		OrganizationId: invitation.OrganizationId,
		Email:          invitation.Email,
		Role:           invitation.Role,
		InvitedBy:      invitation.InvitedBy,
		ExpiresAt:      invitation.ExpiresAt,
		CreatedAt:      invitation.CreatedAt,
	}
}
