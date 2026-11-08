package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type MemberRolesRequest struct {
	Version uint64   `json:"version"`
	RoleIds []uint64 `json:"role_ids"`
}

type MemberPolicyRequest struct {
	Version  uint64          `json:"version"`
	Document json.RawMessage `json:"document"`
}

type RemoveMemberPolicyRequest struct {
	Version uint64 `json:"version"`
}

type RoleRefResponse struct {
	Id   uint64 `json:"id"`
	Name string `json:"name"`
}

type MemberResponse struct {
	UserId   uint64              `json:"user_id"`
	Name     string              `json:"name"`
	Email    string              `json:"email"`
	Image    string              `json:"image"`
	Roles    []RoleRefResponse   `json:"roles"`
	Policy   *PolicyDocumentBody `json:"policy"`
	Version  uint64              `json:"version"`
	JoinedAt time.Time           `json:"joined_at"`
}

type ListMembersRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type MemberHandler struct {
	members port.MemberService
}

func NewMemberHandler(members port.MemberService) *MemberHandler {
	return &MemberHandler{members: members}
}

func (h *MemberHandler) List(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}

	req := ListMembersRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	members, err := h.members.ListMembers(c.Request().Context(), domain.ListMembersQuery{ProjectId: project.Id, Page: page})
	if err != nil {
		return err
	}

	responses := make([]MemberResponse, 0, len(members.Items))
	for _, member := range members.Items {
		responses = append(responses, newMemberResponse(member))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[MemberResponse]{Items: responses, NextCursor: members.NextCursor}})
}

func (h *MemberHandler) SetRoles(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	memberId, err := IdParam(c, "userId")
	if err != nil {
		return err
	}
	var req MemberRolesRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Version == 0 || len(req.RoleIds) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "version and role_ids are required")
	}
	if err := checkBodyIds("role_ids", req.RoleIds...); err != nil {
		return err
	}

	command := domain.SetMemberRolesCommand{UserId: userId, ProjectId: project.Id, MemberId: memberId, Version: req.Version, RoleIds: req.RoleIds}
	member, err := h.members.SetMemberRoles(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newMemberResponse(member)})
}

func (h *MemberHandler) SetPolicy(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	memberId, err := IdParam(c, "userId")
	if err != nil {
		return err
	}
	var req MemberPolicyRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Version == 0 || len(req.Document) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "version and document are required")
	}
	document, err := decodePolicyDocument(req.Document)
	if err != nil {
		return err
	}

	command := domain.SetMemberPolicyCommand{UserId: userId, ProjectId: project.Id, ProjectKey: project.Key, MemberId: memberId, Version: req.Version, Document: document}
	member, err := h.members.SetMemberPolicy(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newMemberResponse(member)})
}

func (h *MemberHandler) RemovePolicy(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	memberId, err := IdParam(c, "userId")
	if err != nil {
		return err
	}

	var req RemoveMemberPolicyRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Version == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "version is required")
	}

	command := domain.RemoveMemberPolicyCommand{UserId: userId, ProjectId: project.Id, MemberId: memberId, Version: req.Version}
	member, err := h.members.RemoveMemberPolicy(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newMemberResponse(member)})
}

func (h *MemberHandler) Remove(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	memberId, err := IdParam(c, "userId")
	if err != nil {
		return err
	}

	_, byApiKey := ContextApiKey(c)
	command := domain.RemoveMemberCommand{UserId: userId, ProjectId: project.Id, MemberId: memberId, ByApiKey: byApiKey}
	if err := h.members.RemoveMember(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func (h *MemberHandler) Leave(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}

	projectKey, err := KeyParam(c, "projectKey")
	if err != nil {
		return err
	}

	command := domain.LeaveProjectCommand{UserId: user.Id, ProjectKey: projectKey}
	if err := h.members.LeaveProject(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func newMemberResponse(member domain.Member) MemberResponse {
	roles := make([]RoleRefResponse, 0, len(member.Roles))
	for _, role := range member.Roles {
		roles = append(roles, RoleRefResponse{Id: role.Id, Name: role.Name})
	}
	var policy *PolicyDocumentBody
	if member.Policy != nil {
		body := newPolicyDocumentBody(*member.Policy)
		policy = &body
	}
	return MemberResponse{
		UserId:   member.UserId,
		Name:     member.Name,
		Email:    member.Email,
		Image:    member.Image,
		Roles:    roles,
		Policy:   policy,
		Version:  member.Version,
		JoinedAt: member.JoinedAt,
	}
}
