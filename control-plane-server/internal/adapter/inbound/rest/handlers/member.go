package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type MemberRoleRequest struct {
	Role string `json:"role"`
}

type PermissionOverrideRequest struct {
	PermissionId uint64 `json:"permission_id"`
	Effect       string `json:"effect"`
}

type AddPermissionsRequest struct {
	Overrides []PermissionOverrideRequest `json:"overrides"`
}

type RemovePermissionsRequest struct {
	PermissionIds []uint64 `query:"permission_ids"`
}

type EnvironmentRoleRequest struct {
	Role string `json:"role"`
}

type AddEnvironmentPermissionsRequest struct {
	Overrides []PermissionOverrideRequest `json:"overrides"`
}

type RemoveEnvironmentPermissionsRequest struct {
	PermissionIds []uint64 `query:"permission_ids"`
}

type PermissionOverrideResponse struct {
	PermissionId uint64        `json:"permission_id"`
	Permission   string        `json:"permission"`
	Effect       domain.Effect `json:"effect"`
}

type MemberEnvironmentResponse struct {
	EnvironmentId uint64                       `json:"environment_id"`
	Role          *string                      `json:"role"`
	Overrides     []PermissionOverrideResponse `json:"overrides"`
}

type MemberResponse struct {
	UserId       uint64                       `json:"user_id"`
	Name         string                       `json:"name"`
	Email        string                       `json:"email"`
	Image        string                       `json:"image"`
	Role         string                       `json:"role"`
	Overrides    []PermissionOverrideResponse `json:"overrides"`
	Environments []MemberEnvironmentResponse  `json:"environments"`
	JoinedAt     time.Time                    `json:"joined_at"`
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

	members, err := h.members.ListMembers(c.Request().Context(), domain.ListMembersQuery{ProjectId: project.Id})
	if err != nil {
		return err
	}

	responses := make([]MemberResponse, 0, len(members))
	for _, member := range members {
		responses = append(responses, newMemberResponse(member))
	}
	return c.JSON(http.StatusOK, Response{Data: responses})
}

func (h *MemberHandler) UpdateRole(c *echo.Context) error {
	user, err := ContextUser(c)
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
	var req MemberRoleRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody
	}
	if req.Role == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "role is required")
	}

	command := domain.UpdateMemberRoleCommand{UserId: user.Id, ProjectId: project.Id, MemberId: memberId, Role: req.Role}
	member, err := h.members.UpdateMemberRole(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newMemberResponse(member)})
}

func (h *MemberHandler) Remove(c *echo.Context) error {
	user, err := ContextUser(c)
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

	command := domain.RemoveMemberCommand{UserId: user.Id, ProjectId: project.Id, MemberId: memberId}
	if err := h.members.RemoveMember(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func (h *MemberHandler) AddPermissions(c *echo.Context) error {
	user, err := ContextUser(c)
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
	var req AddPermissionsRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody
	}
	if len(req.Overrides) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "overrides is required")
	}

	command := domain.AddMemberPermissionsCommand{UserId: user.Id, ProjectId: project.Id, MemberId: memberId, Overrides: newPermissionOverrides(req.Overrides)}
	member, err := h.members.AddMemberPermissions(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newMemberResponse(member)})
}

func (h *MemberHandler) RemovePermissions(c *echo.Context) error {
	user, err := ContextUser(c)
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
	var req RemovePermissionsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid permission_ids")
	}
	if len(req.PermissionIds) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "permission_ids is required")
	}

	command := domain.RemoveMemberPermissionsCommand{UserId: user.Id, ProjectId: project.Id, MemberId: memberId, PermissionIds: req.PermissionIds}
	member, err := h.members.RemoveMemberPermissions(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newMemberResponse(member)})
}

func (h *MemberHandler) SetEnvironmentRole(c *echo.Context) error {
	user, err := ContextUser(c)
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
	environmentId, err := IdParam(c, "environmentId")
	if err != nil {
		return err
	}
	var req EnvironmentRoleRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody
	}
	if req.Role == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "role is required")
	}

	command := domain.SetMemberEnvironmentRoleCommand{UserId: user.Id, ProjectId: project.Id, MemberId: memberId, EnvironmentId: environmentId, Role: req.Role}
	member, err := h.members.SetMemberEnvironmentRole(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newMemberResponse(member)})
}

func (h *MemberHandler) RemoveEnvironmentRole(c *echo.Context) error {
	user, err := ContextUser(c)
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
	environmentId, err := IdParam(c, "environmentId")
	if err != nil {
		return err
	}

	command := domain.RemoveMemberEnvironmentRoleCommand{UserId: user.Id, ProjectId: project.Id, MemberId: memberId, EnvironmentId: environmentId}
	member, err := h.members.RemoveMemberEnvironmentRole(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newMemberResponse(member)})
}

func (h *MemberHandler) AddEnvironmentPermissions(c *echo.Context) error {
	user, err := ContextUser(c)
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
	environmentId, err := IdParam(c, "environmentId")
	if err != nil {
		return err
	}
	var req AddEnvironmentPermissionsRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody
	}
	if len(req.Overrides) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "overrides is required")
	}

	command := domain.AddMemberEnvironmentPermissionsCommand{UserId: user.Id, ProjectId: project.Id, MemberId: memberId, EnvironmentId: environmentId, Overrides: newPermissionOverrides(req.Overrides)}
	member, err := h.members.AddMemberEnvironmentPermissions(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newMemberResponse(member)})
}

func (h *MemberHandler) RemoveEnvironmentPermissions(c *echo.Context) error {
	user, err := ContextUser(c)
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
	environmentId, err := IdParam(c, "environmentId")
	if err != nil {
		return err
	}
	var req RemoveEnvironmentPermissionsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid permission_ids")
	}
	if len(req.PermissionIds) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "permission_ids is required")
	}

	command := domain.RemoveMemberEnvironmentPermissionsCommand{UserId: user.Id, ProjectId: project.Id, MemberId: memberId, EnvironmentId: environmentId, PermissionIds: req.PermissionIds}
	member, err := h.members.RemoveMemberEnvironmentPermissions(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newMemberResponse(member)})
}

func newMemberResponse(member domain.Member) MemberResponse {
	environments := make([]MemberEnvironmentResponse, 0, len(member.Environments))
	for _, environment := range member.Environments {
		environments = append(environments, MemberEnvironmentResponse{EnvironmentId: environment.EnvironmentId, Role: environment.Role, Overrides: newPermissionOverrideResponses(environment.Overrides)})
	}
	return MemberResponse{
		UserId:       member.UserId,
		Name:         member.Name,
		Email:        member.Email,
		Image:        member.Image,
		Role:         member.Role,
		Overrides:    newPermissionOverrideResponses(member.Overrides),
		Environments: environments,
		JoinedAt:     member.JoinedAt,
	}
}

func newPermissionOverrides(requests []PermissionOverrideRequest) []domain.PermissionOverride {
	overrides := make([]domain.PermissionOverride, 0, len(requests))
	for _, request := range requests {
		overrides = append(overrides, domain.PermissionOverride{PermissionId: request.PermissionId, Effect: domain.Effect(request.Effect)})
	}
	return overrides
}

func newPermissionOverrideResponses(overrides []domain.PermissionOverride) []PermissionOverrideResponse {
	responses := make([]PermissionOverrideResponse, 0, len(overrides))
	for _, override := range overrides {
		responses = append(responses, PermissionOverrideResponse{PermissionId: override.PermissionId, Permission: override.Permission, Effect: override.Effect})
	}
	return responses
}
