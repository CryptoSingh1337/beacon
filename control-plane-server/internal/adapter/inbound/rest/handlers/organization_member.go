package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type OrganizationMemberRoleRequest struct {
	Role string `json:"role"`
}

type OrganizationMemberResponse struct {
	UserId   uint64                  `json:"user_id"`
	Name     string                  `json:"name"`
	Email    string                  `json:"email"`
	Image    string                  `json:"image"`
	Role     domain.OrganizationRole `json:"role"`
	JoinedAt time.Time               `json:"joined_at"`
}

type ListOrganizationMembersRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type OrganizationMemberHandler struct {
	members port.OrganizationMemberService
}

func NewOrganizationMemberHandler(members port.OrganizationMemberService) *OrganizationMemberHandler {
	return &OrganizationMemberHandler{members: members}
}

func (h *OrganizationMemberHandler) List(c *echo.Context) error {
	organization, err := ContextOrganization(c)
	if err != nil {
		return err
	}

	req := ListOrganizationMembersRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	query := domain.ListOrganizationMembersQuery{OrganizationId: organization.Id, Page: page}
	members, err := h.members.ListOrganizationMembers(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]OrganizationMemberResponse, 0, len(members.Items))
	for _, member := range members.Items {
		responses = append(responses, newOrganizationMemberResponse(member))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[OrganizationMemberResponse]{Items: responses, NextCursor: members.NextCursor}})
}

func (h *OrganizationMemberHandler) SetRole(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	organization, err := ContextOrganization(c)
	if err != nil {
		return err
	}
	memberId, err := IdParam(c, "userId")
	if err != nil {
		return err
	}
	var req OrganizationMemberRoleRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Role == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "role is required")
	}

	command := domain.SetOrganizationMemberRoleCommand{UserId: user.Id, OrganizationId: organization.Id, MemberId: memberId, Role: domain.OrganizationRole(req.Role)}
	member, err := h.members.SetOrganizationMemberRole(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newOrganizationMemberResponse(member)})
}

func (h *OrganizationMemberHandler) Remove(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	organization, err := ContextOrganization(c)
	if err != nil {
		return err
	}
	memberId, err := IdParam(c, "userId")
	if err != nil {
		return err
	}

	command := domain.RemoveOrganizationMemberCommand{UserId: user.Id, OrganizationId: organization.Id, MemberId: memberId}
	if err := h.members.RemoveOrganizationMember(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func (h *OrganizationMemberHandler) Leave(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	organization, err := ContextOrganization(c)
	if err != nil {
		return err
	}

	command := domain.LeaveOrganizationCommand{UserId: user.Id, OrganizationId: organization.Id}
	if err := h.members.LeaveOrganization(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func newOrganizationMemberResponse(member domain.OrganizationMemberWithUser) OrganizationMemberResponse {
	return OrganizationMemberResponse{
		UserId:   member.UserId,
		Name:     member.Name,
		Email:    member.Email,
		Image:    member.Image,
		Role:     member.Role,
		JoinedAt: member.JoinedAt,
	}
}
