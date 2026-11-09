package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type CreateSegmentRequest struct {
	Key         string  `json:"key"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Expression  string  `json:"expression"`
}

type UpdateSegmentRequest struct {
	Version     uint64  `json:"version"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Expression  string  `json:"expression"`
}

type ListSegmentsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type ListSegmentFlagsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type SegmentResponse struct {
	Id          uint64     `json:"id"`
	ProjectId   uint64     `json:"project_id"`
	Key         string     `json:"key"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	Expression  string     `json:"expression"`
	Version     uint64     `json:"version"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}

type SegmentFlagResponse struct {
	Id             uint64 `json:"id"`
	Key            string `json:"key"`
	Name           string `json:"name"`
	EnvironmentId  uint64 `json:"environment_id"`
	EnvironmentKey string `json:"environment_key"`
}

type SegmentHandler struct {
	segments port.SegmentService
}

func NewSegmentHandler(segments port.SegmentService) *SegmentHandler {
	return &SegmentHandler{segments: segments}
}

func (h *SegmentHandler) List(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}

	req := ListSegmentsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	query := domain.ListSegmentsQuery{ProjectId: project.Id, Page: page}
	segments, err := h.segments.ListSegments(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]SegmentResponse, 0, len(segments.Items))
	for _, segment := range segments.Items {
		responses = append(responses, newSegmentResponse(segment))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[SegmentResponse]{Items: responses, NextCursor: segments.NextCursor}})
}

func (h *SegmentHandler) Create(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	var req CreateSegmentRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Key == "" || req.Name == "" || req.Expression == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "key, name and expression are required")
	}

	command := domain.CreateSegmentCommand{
		UserId:      userId,
		ProjectId:   project.Id,
		Key:         req.Key,
		Name:        req.Name,
		Description: req.Description,
		Expression:  req.Expression,
	}
	segment, err := h.segments.CreateSegment(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, Response{Data: newSegmentResponse(segment)})
}

func (h *SegmentHandler) Update(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	segmentId, err := IdParam(c, "segmentId")
	if err != nil {
		return err
	}
	var req UpdateSegmentRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Version == 0 || req.Name == "" || req.Expression == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "version, name and expression are required")
	}

	command := domain.UpdateSegmentCommand{
		UserId:      userId,
		ProjectId:   project.Id,
		SegmentId:   segmentId,
		Version:     req.Version,
		Name:        req.Name,
		Description: req.Description,
		Expression:  req.Expression,
	}
	segment, request, err := h.segments.UpdateSegment(c.Request().Context(), command)
	if err != nil {
		return err
	}
	if request != nil {
		return c.JSON(http.StatusAccepted, Response{Data: newChangeRequestResponse(*request)})
	}

	return c.JSON(http.StatusOK, Response{Data: newSegmentResponse(segment)})
}

func (h *SegmentHandler) Delete(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	segmentId, err := IdParam(c, "segmentId")
	if err != nil {
		return err
	}

	command := domain.DeleteSegmentCommand{UserId: userId, ProjectId: project.Id, SegmentId: segmentId}
	if err := h.segments.DeleteSegment(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func (h *SegmentHandler) ListFlags(c *echo.Context) error {
	access, err := ContextAccess(c)
	if err != nil {
		return err
	}
	segmentId, err := IdParam(c, "segmentId")
	if err != nil {
		return err
	}

	req := ListSegmentFlagsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	query := domain.ListSegmentFlagsQuery{Access: access, SegmentId: segmentId, Page: page}
	flags, err := h.segments.ListSegmentFlags(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]SegmentFlagResponse, 0, len(flags.Items))
	for _, flag := range flags.Items {
		responses = append(responses, SegmentFlagResponse{Id: flag.Id, Key: flag.Key, Name: flag.Name, EnvironmentId: flag.EnvironmentId, EnvironmentKey: flag.EnvironmentKey})
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[SegmentFlagResponse]{Items: responses, NextCursor: flags.NextCursor}})
}

func newSegmentResponse(segment domain.Segment) SegmentResponse {
	return SegmentResponse{
		Id:          segment.Id,
		ProjectId:   segment.ProjectId,
		Key:         segment.Key,
		Name:        segment.Name,
		Description: segment.Description,
		Expression:  segment.Expression,
		Version:     segment.Version,
		CreatedAt:   segment.CreatedAt,
		UpdatedAt:   segment.UpdatedAt,
	}
}
