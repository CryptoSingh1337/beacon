package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type ListContextAttributesRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type CreateContextAttributeRequest struct {
	Path          string   `json:"path"`
	Type          string   `json:"type"`
	Description   *string  `json:"description"`
	AllowedValues []string `json:"allowed_values"`
	Identifier    bool     `json:"identifier"`
}

type ImportContextAttributesRequest struct {
	Sample map[string]any `json:"sample"`
}

type UpdateContextAttributeRequest struct {
	Version       uint64   `json:"version"`
	Type          string   `json:"type"`
	Description   *string  `json:"description"`
	AllowedValues []string `json:"allowed_values"`
	Identifier    bool     `json:"identifier"`
}

type ListContextAttributeFlagsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type ListContextAttributeSegmentsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type CheckRulesRequest struct {
	Expressions []string `json:"expressions"`
}

type ContextAttributeResponse struct {
	Id            uint64                      `json:"id"`
	ProjectId     uint64                      `json:"project_id"`
	Path          string                      `json:"path"`
	Type          domain.ContextAttributeType `json:"type"`
	Description   *string                     `json:"description"`
	AllowedValues []string                    `json:"allowed_values"`
	Identifier    bool                        `json:"identifier"`
	Version       uint64                      `json:"version"`
	CreatedAt     time.Time                   `json:"created_at"`
	UpdatedAt     *time.Time                  `json:"updated_at"`
}

type ContextAttributeImportResponse struct {
	Added   []ContextAttributeResponse `json:"added"`
	Skipped []SkippedAttributeBody     `json:"skipped"`
}

type SkippedAttributeBody struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type AttributeFlagResponse struct {
	Id             uint64 `json:"id"`
	Key            string `json:"key"`
	Name           string `json:"name"`
	EnvironmentId  uint64 `json:"environment_id"`
	EnvironmentKey string `json:"environment_key"`
}

type CheckRulesResponse struct {
	Results []RuleCheckBody `json:"results"`
}

type RuleCheckBody struct {
	Error    *string           `json:"error"`
	Warnings []RuleWarningBody `json:"warnings"`
}

type RuleWarningBody struct {
	Code    domain.RuleWarningCode `json:"code"`
	Path    string                 `json:"path"`
	Message string                 `json:"message"`
}

type ContextAttributeHandler struct {
	attributes port.ContextAttributeService
}

func NewContextAttributeHandler(attributes port.ContextAttributeService) *ContextAttributeHandler {
	return &ContextAttributeHandler{attributes: attributes}
}

func (h *ContextAttributeHandler) List(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}

	req := ListContextAttributesRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	attributes, err := h.attributes.ListContextAttributes(c.Request().Context(), domain.ListContextAttributesQuery{ProjectId: project.Id, Page: page})
	if err != nil {
		return err
	}

	responses := make([]ContextAttributeResponse, 0, len(attributes.Items))
	for _, attribute := range attributes.Items {
		responses = append(responses, newContextAttributeResponse(attribute))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[ContextAttributeResponse]{Items: responses, NextCursor: attributes.NextCursor}})
}

func (h *ContextAttributeHandler) Create(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	var req CreateContextAttributeRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Path == "" || req.Type == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "path and type are required")
	}

	command := domain.CreateContextAttributeCommand{
		UserId:        userId,
		ProjectId:     project.Id,
		Path:          req.Path,
		Type:          domain.ContextAttributeType(req.Type),
		Description:   req.Description,
		AllowedValues: req.AllowedValues,
		Identifier:    req.Identifier,
	}
	attribute, err := h.attributes.CreateContextAttribute(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, Response{Data: newContextAttributeResponse(attribute)})
}

func (h *ContextAttributeHandler) Import(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	var req ImportContextAttributesRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Sample == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "sample is required")
	}

	command := domain.ImportContextAttributesCommand{UserId: userId, ProjectId: project.Id, Sample: req.Sample}
	result, err := h.attributes.ImportContextAttributes(c.Request().Context(), command)
	if err != nil {
		return err
	}

	response := ContextAttributeImportResponse{
		Added:   make([]ContextAttributeResponse, 0, len(result.Added)),
		Skipped: make([]SkippedAttributeBody, 0, len(result.Skipped)),
	}
	for _, attribute := range result.Added {
		response.Added = append(response.Added, newContextAttributeResponse(attribute))
	}
	for _, skipped := range result.Skipped {
		response.Skipped = append(response.Skipped, SkippedAttributeBody{Path: skipped.Path, Reason: skipped.Reason})
	}
	return c.JSON(http.StatusOK, Response{Data: response})
}

func (h *ContextAttributeHandler) Check(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	var req CheckRulesRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Expressions == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "expressions is required")
	}

	checks, err := h.attributes.CheckRules(c.Request().Context(), domain.CheckRulesQuery{ProjectId: project.Id, Expressions: req.Expressions})
	if err != nil {
		return err
	}

	results := make([]RuleCheckBody, 0, len(checks))
	for _, check := range checks {
		body := RuleCheckBody{Warnings: make([]RuleWarningBody, 0, len(check.Warnings))}
		if check.Err != nil {
			message := check.Err.Error()
			body.Error = &message
		}
		for _, warning := range check.Warnings {
			body.Warnings = append(body.Warnings, RuleWarningBody{Code: warning.Code, Path: warning.Path, Message: warning.Message})
		}
		results = append(results, body)
	}
	return c.JSON(http.StatusOK, Response{Data: CheckRulesResponse{Results: results}})
}

func (h *ContextAttributeHandler) Update(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	attributeId, err := IdParam(c, "attributeId")
	if err != nil {
		return err
	}
	var req UpdateContextAttributeRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Version == 0 || req.Type == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "version and type are required")
	}

	command := domain.UpdateContextAttributeCommand{
		UserId:        userId,
		ProjectId:     project.Id,
		AttributeId:   attributeId,
		Version:       req.Version,
		Type:          domain.ContextAttributeType(req.Type),
		Description:   req.Description,
		AllowedValues: req.AllowedValues,
		Identifier:    req.Identifier,
	}
	attribute, err := h.attributes.UpdateContextAttribute(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newContextAttributeResponse(attribute)})
}

func (h *ContextAttributeHandler) Delete(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	attributeId, err := IdParam(c, "attributeId")
	if err != nil {
		return err
	}

	command := domain.DeleteContextAttributeCommand{UserId: userId, ProjectId: project.Id, AttributeId: attributeId}
	if err := h.attributes.DeleteContextAttribute(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func (h *ContextAttributeHandler) ListFlags(c *echo.Context) error {
	access, err := ContextAccess(c)
	if err != nil {
		return err
	}
	attributeId, err := IdParam(c, "attributeId")
	if err != nil {
		return err
	}

	req := ListContextAttributeFlagsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	query := domain.ListContextAttributeFlagsQuery{Access: access, AttributeId: attributeId, Page: page}
	flags, err := h.attributes.ListContextAttributeFlags(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]AttributeFlagResponse, 0, len(flags.Items))
	for _, flag := range flags.Items {
		responses = append(responses, AttributeFlagResponse{Id: flag.Id, Key: flag.Key, Name: flag.Name, EnvironmentId: flag.EnvironmentId, EnvironmentKey: flag.EnvironmentKey})
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[AttributeFlagResponse]{Items: responses, NextCursor: flags.NextCursor}})
}

func (h *ContextAttributeHandler) ListSegments(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	attributeId, err := IdParam(c, "attributeId")
	if err != nil {
		return err
	}

	req := ListContextAttributeSegmentsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	query := domain.ListContextAttributeSegmentsQuery{ProjectId: project.Id, AttributeId: attributeId, Page: page}
	segments, err := h.attributes.ListContextAttributeSegments(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]SegmentResponse, 0, len(segments.Items))
	for _, segment := range segments.Items {
		responses = append(responses, newSegmentResponse(segment))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[SegmentResponse]{Items: responses, NextCursor: segments.NextCursor}})
}

func newContextAttributeResponse(attribute domain.ContextAttribute) ContextAttributeResponse {
	return ContextAttributeResponse{
		Id:            attribute.Id,
		ProjectId:     attribute.ProjectId,
		Path:          attribute.Path,
		Type:          attribute.Type,
		Description:   attribute.Description,
		AllowedValues: attribute.AllowedValues,
		Identifier:    attribute.Identifier,
		Version:       attribute.Version,
		CreatedAt:     attribute.CreatedAt,
		UpdatedAt:     attribute.UpdatedAt,
	}
}
