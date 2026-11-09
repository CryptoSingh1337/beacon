package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type ListProjectAuditEventsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type ListOrganizationAuditEventsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type AuditEventResponse struct {
	Id          uint64                    `json:"id"`
	Type        domain.AuditEventType     `json:"type"`
	Actor       AuditActorResponse        `json:"actor"`
	ApiKey      *AuditApiKeyResponse      `json:"api_key"`
	Mcp         *AuditMcpResponse         `json:"mcp"`
	Target      AuditTargetResponse       `json:"target"`
	Environment *AuditEnvironmentResponse `json:"environment"`
	CreatedAt   time.Time                 `json:"created_at"`
}

type AuditActorResponse struct {
	UserId uint64 `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Image  string `json:"image"`
}

type AuditApiKeyResponse struct {
	Id   uint64 `json:"id"`
	Name string `json:"name"`
}

type AuditMcpResponse struct {
	Id   uint64 `json:"id"`
	Name string `json:"name"`
}

type AuditTargetResponse struct {
	Id   uint64 `json:"id"`
	Name string `json:"name"`
}

type AuditEnvironmentResponse struct {
	Id   uint64 `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
}

type AuditHandler struct {
	audit port.AuditService
}

func NewAuditHandler(audit port.AuditService) *AuditHandler {
	return &AuditHandler{audit: audit}
}

func (h *AuditHandler) ListProject(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}

	req := ListProjectAuditEventsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	query := domain.ListProjectAuditEventsQuery{ProjectId: project.Id, Page: page}
	events, err := h.audit.ListProjectAuditEvents(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]AuditEventResponse, 0, len(events.Items))
	for _, event := range events.Items {
		responses = append(responses, newAuditEventResponse(event))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[AuditEventResponse]{Items: responses, NextCursor: events.NextCursor}})
}

func (h *AuditHandler) ListOrganization(c *echo.Context) error {
	organization, err := ContextOrganization(c)
	if err != nil {
		return err
	}

	req := ListOrganizationAuditEventsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	query := domain.ListOrganizationAuditEventsQuery{OrganizationId: organization.Id, Page: page}
	events, err := h.audit.ListOrganizationAuditEvents(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]AuditEventResponse, 0, len(events.Items))
	for _, event := range events.Items {
		responses = append(responses, newAuditEventResponse(event))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[AuditEventResponse]{Items: responses, NextCursor: events.NextCursor}})
}

func newAuditEventResponse(event domain.AuditEventWithActor) AuditEventResponse {
	response := AuditEventResponse{
		Id:        event.Id,
		Type:      event.Type,
		Actor:     newAuditActorResponse(event.Actor),
		Target:    AuditTargetResponse{Id: event.TargetId, Name: event.TargetName},
		CreatedAt: event.CreatedAt,
	}
	if event.ApiKey != nil {
		response.ApiKey = &AuditApiKeyResponse{Id: event.ApiKey.Id, Name: event.ApiKey.Name}
	}
	if event.Mcp != nil {
		response.Mcp = &AuditMcpResponse{Id: event.Mcp.Id, Name: event.Mcp.Name}
	}
	if event.Environment != nil {
		response.Environment = &AuditEnvironmentResponse{Id: event.Environment.Id, Key: event.Environment.Key, Name: event.Environment.Name}
	}
	return response
}

func newAuditActorResponse(actor domain.AuditActor) AuditActorResponse {
	return AuditActorResponse{UserId: actor.UserId, Name: actor.Name, Email: actor.Email, Image: actor.Image}
}
