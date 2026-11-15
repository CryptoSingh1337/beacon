package handlers

import (
	"net/http"
	"slices"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type ListChangeRequestsRequest struct {
	Cursor        uint64 `query:"cursor"`
	Limit         int    `query:"limit"`
	Status        string `query:"status"`
	EnvironmentId string `query:"environment_id"`
}

type ChangeRequestResponse struct {
	Id            uint64                     `json:"id"`
	ProjectId     uint64                     `json:"project_id"`
	EnvironmentId *uint64                    `json:"environment_id"`
	Type          domain.ChangeRequestType   `json:"type"`
	Status        domain.ChangeRequestStatus `json:"status"`
	TargetName    string                     `json:"target_name"`
	Change        ChangeRequestChangeBody    `json:"change"`
	CreatedBy     AuditActorResponse         `json:"created_by"`
	UpdatedBy     *AuditActorResponse        `json:"updated_by"`
	CreatedAt     time.Time                  `json:"created_at"`
	UpdatedAt     *time.Time                 `json:"updated_at"`
}

type ChangeRequestChangeBody struct {
	Schema              string                  `json:"schema"`
	FlagId              uint64                  `json:"flag_id,omitzero"`
	SegmentId           uint64                  `json:"segment_id,omitzero"`
	Version             uint64                  `json:"version,omitzero"`
	RestoreVersion      uint64                  `json:"restore_version,omitzero"`
	SourceEnvironmentId uint64                  `json:"source_environment_id,omitzero"`
	Flags               []ChangeRequestFlagBody `json:"flags,omitzero"`
	Key                 string                  `json:"key,omitzero"`
	Name                string                  `json:"name,omitzero"`
	Description         *string                 `json:"description,omitzero"`
	Type                domain.FlagType         `json:"type,omitzero"`
	Enabled             *bool                   `json:"enabled,omitzero"`
	Tags                []string                `json:"tags,omitzero"`
	Temporary           *bool                   `json:"temporary,omitzero"`
	Rules               []FlagRuleBody          `json:"rules,omitzero"`
	Rollout             *FlagRolloutBody        `json:"rollout,omitzero"`
	StartsAt            *time.Time              `json:"starts_at,omitempty"`
	EndsAt              *time.Time              `json:"ends_at,omitempty"`
	Expression          string                  `json:"expression,omitzero"`
	Before              *FlagPatchBody          `json:"before,omitzero"`
}

type ChangeRequestFlagBody struct {
	Id            uint64  `json:"id,omitzero"`
	Key           string  `json:"key"`
	Version       uint64  `json:"version"`
	TargetVersion *uint64 `json:"target_version,omitzero"`
}

type FlagPatchBody struct {
	Enabled   *bool    `json:"enabled,omitzero"`
	Tags      []string `json:"tags,omitzero"`
	Temporary *bool    `json:"temporary,omitzero"`
}

type ChangeRequestHandler struct {
	changeRequests port.ChangeRequestService
}

func NewChangeRequestHandler(changeRequests port.ChangeRequestService) *ChangeRequestHandler {
	return &ChangeRequestHandler{changeRequests: changeRequests}
}

func (h *ChangeRequestHandler) List(c *echo.Context) error {
	access, err := ContextAccess(c)
	if err != nil {
		return err
	}

	req := ListChangeRequestsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	status := domain.ChangeRequestStatus(req.Status)
	if status != "" && !slices.Contains([]domain.ChangeRequestStatus{domain.ChangeRequestPending, domain.ChangeRequestApplied, domain.ChangeRequestClosed}, status) {
		return echo.NewHTTPError(http.StatusBadRequest, "status must be PENDING, APPLIED or CLOSED")
	}
	var environmentId *uint64
	if req.EnvironmentId != "" {
		id, err := parseId(req.EnvironmentId, "environment_id")
		if err != nil {
			return err
		}
		environmentId = &id
	}

	query := domain.ListChangeRequestsQuery{Access: access, Status: status, EnvironmentId: environmentId, Page: page}
	requests, err := h.changeRequests.ListChangeRequests(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]ChangeRequestResponse, 0, len(requests.Items))
	for _, request := range requests.Items {
		responses = append(responses, newChangeRequestResponse(request))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[ChangeRequestResponse]{Items: responses, NextCursor: requests.NextCursor}})
}

func (h *ChangeRequestHandler) Get(c *echo.Context) error {
	access, err := ContextAccess(c)
	if err != nil {
		return err
	}
	changeRequestId, err := IdParam(c, "changeRequestId")
	if err != nil {
		return err
	}

	request, err := h.changeRequests.GetChangeRequest(c.Request().Context(), domain.GetChangeRequestQuery{Access: access, ChangeRequestId: changeRequestId})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newChangeRequestResponse(request)})
}

func (h *ChangeRequestHandler) Approve(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	access, err := ContextAccess(c)
	if err != nil {
		return err
	}
	changeRequestId, err := IdParam(c, "changeRequestId")
	if err != nil {
		return err
	}

	command := domain.ApproveChangeRequestCommand{UserId: userId, Access: access, ChangeRequestId: changeRequestId}
	request, err := h.changeRequests.ApproveChangeRequest(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newChangeRequestResponse(request)})
}

func (h *ChangeRequestHandler) Close(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	access, err := ContextAccess(c)
	if err != nil {
		return err
	}
	changeRequestId, err := IdParam(c, "changeRequestId")
	if err != nil {
		return err
	}

	command := domain.CloseChangeRequestCommand{UserId: userId, Access: access, ChangeRequestId: changeRequestId}
	request, err := h.changeRequests.CloseChangeRequest(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newChangeRequestResponse(request)})
}

func newChangeRequestResponse(request domain.ChangeRequestWithActors) ChangeRequestResponse {
	response := ChangeRequestResponse{
		Id:            request.Id,
		ProjectId:     request.ProjectId,
		EnvironmentId: request.EnvironmentId,
		Type:          request.Type,
		Status:        request.Status,
		TargetName:    request.TargetName,
		Change:        newChangeRequestChangeBody(request.Change),
		CreatedBy:     newAuditActorResponse(request.Author),
		CreatedAt:     request.CreatedAt,
		UpdatedAt:     request.UpdatedAt,
	}
	if request.Resolver != nil {
		resolver := newAuditActorResponse(*request.Resolver)
		response.UpdatedBy = &resolver
	}
	return response
}

func newChangeRequestChangeBody(change domain.ChangeRequestChange) ChangeRequestChangeBody {
	body := ChangeRequestChangeBody{
		Schema:              change.Schema,
		FlagId:              change.FlagId,
		SegmentId:           change.SegmentId,
		Version:             change.Version,
		RestoreVersion:      change.RestoreVersion,
		SourceEnvironmentId: change.SourceEnvironmentId,
		Key:                 change.Key,
		Name:                change.Name,
		Description:         change.Description,
		Type:                change.Type,
		Enabled:             change.Enabled,
		Tags:                change.Tags,
		Temporary:           change.Temporary,
		Rollout:             newFlagRolloutBody(change.Rollout),
		StartsAt:            change.StartsAt,
		EndsAt:              change.EndsAt,
		Expression:          change.Expression,
	}
	if change.Rules != nil {
		body.Rules = newFlagRuleBodies(change.Rules)
	}
	for _, flag := range change.Flags {
		body.Flags = append(body.Flags, ChangeRequestFlagBody{Id: flag.Id, Key: flag.Key, Version: flag.Version, TargetVersion: flag.TargetVersion})
	}
	if change.Before != nil {
		body.Before = &FlagPatchBody{Enabled: change.Before.Enabled, Tags: change.Before.Tags, Temporary: change.Before.Temporary}
	}
	return body
}
