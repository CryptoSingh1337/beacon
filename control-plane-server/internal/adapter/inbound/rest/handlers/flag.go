package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type CreateFlagRequest struct {
	Key         string          `json:"key"`
	Name        string          `json:"name"`
	Description *string         `json:"description"`
	Type        string          `json:"type"`
	Enabled     bool            `json:"enabled"`
	Tags        []string        `json:"tags"`
	Temporary   *bool           `json:"temporary"`
	Rules       []FlagRuleBody  `json:"rules"`
	Rollout     json.RawMessage `json:"rollout"`
	StartsAt    *time.Time      `json:"starts_at"`
	EndsAt      *time.Time      `json:"ends_at"`
}

type UpdateFlagRequest struct {
	Version     uint64          `json:"version"`
	Name        string          `json:"name"`
	Description *string         `json:"description"`
	Rules       []FlagRuleBody  `json:"rules"`
	Rollout     json.RawMessage `json:"rollout"`
	StartsAt    *time.Time      `json:"starts_at"`
	EndsAt      *time.Time      `json:"ends_at"`
}

type PatchFlagRequest struct {
	Enabled   *bool    `json:"enabled"`
	Tags      []string `json:"tags"`
	Temporary *bool    `json:"temporary"`
}

type ArchiveFlagsRequest struct {
	FlagIds []uint64 `json:"flag_ids"`
}

type UnarchiveFlagsRequest struct {
	FlagIds []uint64 `json:"flag_ids"`
}

type CompareFlagsRequest struct {
	SourceEnvironmentId string `query:"source_environment_id"`
	Differs             string `query:"differs"`
	Cursor              uint64 `query:"cursor"`
	Limit               int    `query:"limit"`
}

type FlagComparisonResponse struct {
	Source FlagResponse  `json:"source"`
	Target *FlagResponse `json:"target"`
}

type PromoteFlagsRequest struct {
	SourceEnvironmentId uint64            `json:"source_environment_id"`
	Flags               []PromoteFlagBody `json:"flags"`
}

type PromoteFlagBody struct {
	Key           string  `json:"key"`
	Version       uint64  `json:"version"`
	TargetVersion *uint64 `json:"target_version"`
}

type FlagRolloutBody struct {
	Type     domain.RolloutStrategyType `json:"type"`
	Config   RolloutConfigBody          `json:"config"`
	StartsAt *time.Time                 `json:"starts_at,omitempty"`
}

type FlagRuleBody struct {
	Id         string          `json:"id"`
	Expression *string         `json:"expression"`
	Value      json.RawMessage `json:"value"`
}

type FlagResponse struct {
	Id              uint64           `json:"id"`
	EnvironmentId   uint64           `json:"environment_id"`
	Key             string           `json:"key"`
	Name            string           `json:"name"`
	Description     *string          `json:"description"`
	Type            domain.FlagType  `json:"type"`
	Enabled         bool             `json:"enabled"`
	Tags            []string         `json:"tags"`
	Temporary       bool             `json:"temporary"`
	Rules           []FlagRuleBody   `json:"rules"`
	Rollout         *FlagRolloutBody `json:"rollout"`
	StartsAt        time.Time        `json:"starts_at"`
	EndsAt          *time.Time       `json:"ends_at"`
	ArchivedAt      *time.Time       `json:"archived_at"`
	LastEvaluatedAt *time.Time       `json:"last_evaluated_at"`
	Version         uint64           `json:"version"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       *time.Time       `json:"updated_at"`
}

type FlagSummaryResponse struct {
	Id            uint64           `json:"id"`
	EnvironmentId uint64           `json:"environment_id"`
	Key           string           `json:"key"`
	Name          string           `json:"name"`
	Description   *string          `json:"description"`
	Type          domain.FlagType  `json:"type"`
	Enabled       bool             `json:"enabled"`
	Tags          []string         `json:"tags"`
	Temporary     bool             `json:"temporary"`
	Rollout       *FlagRolloutBody `json:"rollout"`
	StartsAt      time.Time        `json:"starts_at"`
	EndsAt        *time.Time       `json:"ends_at"`
	ArchivedAt    *time.Time       `json:"archived_at"`
}

type TestFlagRequest struct {
	Data map[string]any `json:"data"`
}

type FlagTestResponse struct {
	Reason  domain.FlagTestReason `json:"reason"`
	RuleId  *string               `json:"rule_id"`
	Value   json.RawMessage       `json:"value"`
	Rules   []RuleResultBody      `json:"rules"`
	Rollout *RolloutTestBody      `json:"rollout"`
}

type RolloutTestBody struct {
	Percentage float64  `json:"percentage"`
	Bucket     *float64 `json:"bucket"`
	Included   bool     `json:"included"`
	Error      *string  `json:"error"`
}

type RuleResultBody struct {
	Id      string  `json:"id"`
	Matched bool    `json:"matched"`
	Error   *string `json:"error"`
}

type ListFlagsRequest struct {
	Cursor   uint64   `query:"cursor"`
	Limit    int      `query:"limit"`
	Query    string   `query:"q"`
	Tags     []string `query:"tag"`
	Archived string   `query:"archived"`
}

type ListFlagVersionsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type RestoreFlagVersionRequest struct {
	Version uint64 `json:"version"`
}

type FlagVersionResponse struct {
	Version     uint64           `json:"version"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	Rules       []FlagRuleBody   `json:"rules"`
	Rollout     *FlagRolloutBody `json:"rollout"`
	StartsAt    time.Time        `json:"starts_at"`
	EndsAt      *time.Time       `json:"ends_at"`
	CreatedBy   string           `json:"created_by"`
	CreatedAt   time.Time        `json:"created_at"`
}

type FlagHandler struct {
	flags port.FlagService
}

func NewFlagHandler(flags port.FlagService) *FlagHandler {
	return &FlagHandler{flags: flags}
}

func (h *FlagHandler) Create(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}
	var req CreateFlagRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Key == "" || req.Name == "" || req.Type == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "key, name and type are required")
	}
	rollout, err := decodeFlagRollout(req.Rollout)
	if err != nil {
		return err
	}

	command := domain.CreateFlagCommand{
		UserId:         userId,
		ProjectId:      project.Id,
		EnvironmentId:  environment.Id,
		ProjectKey:     project.Key,
		EnvironmentKey: environment.Key,
		Key:            req.Key,
		Name:           req.Name,
		Description:    req.Description,
		Type:           domain.FlagType(req.Type),
		Enabled:        req.Enabled,
		Tags:           req.Tags,
		Temporary:      req.Temporary,
		Rules:          newFlagRules(req.Rules),
		Rollout:        rollout,
		StartsAt:       req.StartsAt,
		EndsAt:         req.EndsAt,
	}
	flag, request, err := h.flags.CreateFlag(c.Request().Context(), command)
	if err != nil {
		return err
	}
	if request != nil {
		return c.JSON(http.StatusAccepted, Response{Data: newChangeRequestResponse(*request)})
	}

	return c.JSON(http.StatusCreated, Response{Data: newFlagResponse(flag)})
}

func (h *FlagHandler) List(c *echo.Context) error {
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}

	req := ListFlagsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	var archived bool
	switch req.Archived {
	case "", "false":
	case "true":
		archived = true
	default:
		return echo.NewHTTPError(http.StatusBadRequest, "archived must be true or false")
	}

	query := domain.ListFlagsQuery{
		EnvironmentId: environment.Id,
		Filter:        domain.FlagFilter{Search: req.Query, Tags: req.Tags, Archived: archived},
		Page:          page,
	}
	flags, err := h.flags.ListFlags(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]FlagSummaryResponse, 0, len(flags.Items))
	for _, flag := range flags.Items {
		responses = append(responses, newFlagSummaryResponse(flag))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[FlagSummaryResponse]{Items: responses, NextCursor: flags.NextCursor}})
}

func (h *FlagHandler) ListTags(c *echo.Context) error {
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}

	tags, err := h.flags.ListFlagTags(c.Request().Context(), domain.ListFlagTagsQuery{EnvironmentId: environment.Id})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: tags})
}

func (h *FlagHandler) Get(c *echo.Context) error {
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}
	flagId, err := IdParam(c, "flagId")
	if err != nil {
		return err
	}

	flag, err := h.flags.GetFlag(c.Request().Context(), domain.GetFlagQuery{EnvironmentId: environment.Id, FlagId: flagId})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newFlagResponse(flag)})
}

func (h *FlagHandler) Test(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}
	flagId, err := IdParam(c, "flagId")
	if err != nil {
		return err
	}
	var req TestFlagRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Data == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "data is required")
	}

	query := domain.TestFlagQuery{ProjectId: project.Id, EnvironmentId: environment.Id, FlagId: flagId, Data: req.Data}
	test, err := h.flags.TestFlag(c.Request().Context(), query)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newFlagTestResponse(test)})
}

func (h *FlagHandler) Update(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}
	flagId, err := IdParam(c, "flagId")
	if err != nil {
		return err
	}
	var req UpdateFlagRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Version == 0 || req.Name == "" || req.Rules == nil || req.StartsAt == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "version, name, rules and starts_at are required")
	}
	rollout, err := decodeFlagRollout(req.Rollout)
	if err != nil {
		return err
	}

	command := domain.UpdateFlagCommand{
		UserId:         userId,
		ProjectId:      project.Id,
		EnvironmentId:  environment.Id,
		ProjectKey:     project.Key,
		EnvironmentKey: environment.Key,
		FlagId:         flagId,
		Version:        req.Version,
		Name:           req.Name,
		Description:    req.Description,
		Rules:          newFlagRules(req.Rules),
		Rollout:        rollout,
		StartsAt:       *req.StartsAt,
		EndsAt:         req.EndsAt,
	}
	updated, request, err := h.flags.UpdateFlag(c.Request().Context(), command)
	if err != nil {
		return err
	}
	if request != nil {
		return c.JSON(http.StatusAccepted, Response{Data: newChangeRequestResponse(*request)})
	}

	return c.JSON(http.StatusOK, Response{Data: newFlagResponse(updated)})
}

func (h *FlagHandler) ListVersions(c *echo.Context) error {
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}
	flagId, err := IdParam(c, "flagId")
	if err != nil {
		return err
	}

	req := ListFlagVersionsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	query := domain.ListFlagVersionsQuery{EnvironmentId: environment.Id, FlagId: flagId, Page: page}
	versions, err := h.flags.ListFlagVersions(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]FlagVersionResponse, 0, len(versions.Items))
	for _, version := range versions.Items {
		responses = append(responses, newFlagVersionResponse(version))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[FlagVersionResponse]{Items: responses, NextCursor: versions.NextCursor}})
}

func (h *FlagHandler) RestoreVersion(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}
	flagId, err := IdParam(c, "flagId")
	if err != nil {
		return err
	}
	restoreVersion, err := IdParam(c, "version")
	if err != nil {
		return err
	}
	var req RestoreFlagVersionRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Version == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "version is required")
	}

	command := domain.RestoreFlagVersionCommand{
		UserId:         userId,
		ProjectId:      project.Id,
		EnvironmentId:  environment.Id,
		FlagId:         flagId,
		Version:        req.Version,
		RestoreVersion: restoreVersion,
	}
	restored, request, err := h.flags.RestoreFlagVersion(c.Request().Context(), command)
	if err != nil {
		return err
	}
	if request != nil {
		return c.JSON(http.StatusAccepted, Response{Data: newChangeRequestResponse(*request)})
	}

	return c.JSON(http.StatusOK, Response{Data: newFlagResponse(restored)})
}

func (h *FlagHandler) Patch(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}
	flagId, err := IdParam(c, "flagId")
	if err != nil {
		return err
	}
	var req PatchFlagRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Enabled == nil && req.Tags == nil && req.Temporary == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "enabled, tags or temporary is required")
	}
	command := domain.PatchFlagCommand{
		UserId:         userId,
		ProjectId:      project.Id,
		EnvironmentId:  environment.Id,
		ProjectKey:     project.Key,
		EnvironmentKey: environment.Key,
		FlagId:         flagId,
		Patch:          domain.FlagPatch{Enabled: req.Enabled, Tags: req.Tags, Temporary: req.Temporary},
	}
	updated, request, err := h.flags.PatchFlag(c.Request().Context(), command)
	if err != nil {
		return err
	}
	if request != nil {
		return c.JSON(http.StatusAccepted, Response{Data: newChangeRequestResponse(*request)})
	}
	return c.JSON(http.StatusOK, Response{Data: newFlagResponse(updated)})
}

func (h *FlagHandler) Archive(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}
	var req ArchiveFlagsRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if len(req.FlagIds) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "flag_ids is required")
	}
	if err := checkBodyIds("flag_ids", req.FlagIds...); err != nil {
		return err
	}

	command := domain.ArchiveFlagsCommand{UserId: userId, ProjectId: project.Id, EnvironmentId: environment.Id, FlagIds: req.FlagIds}
	archived, request, err := h.flags.ArchiveFlags(c.Request().Context(), command)
	if err != nil {
		return err
	}
	if request != nil {
		return c.JSON(http.StatusAccepted, Response{Data: newChangeRequestResponse(*request)})
	}

	responses := make([]FlagResponse, 0, len(archived))
	for _, flag := range archived {
		responses = append(responses, newFlagResponse(flag))
	}
	return c.JSON(http.StatusOK, Response{Data: responses})
}

func (h *FlagHandler) Unarchive(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}
	var req UnarchiveFlagsRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if len(req.FlagIds) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "flag_ids is required")
	}
	if err := checkBodyIds("flag_ids", req.FlagIds...); err != nil {
		return err
	}

	command := domain.UnarchiveFlagsCommand{UserId: userId, ProjectId: project.Id, EnvironmentId: environment.Id, FlagIds: req.FlagIds}
	unarchived, request, err := h.flags.UnarchiveFlags(c.Request().Context(), command)
	if err != nil {
		return err
	}
	if request != nil {
		return c.JSON(http.StatusAccepted, Response{Data: newChangeRequestResponse(*request)})
	}

	responses := make([]FlagResponse, 0, len(unarchived))
	for _, flag := range unarchived {
		responses = append(responses, newFlagResponse(flag))
	}
	return c.JSON(http.StatusOK, Response{Data: responses})
}

func (h *FlagHandler) Compare(c *echo.Context) error {
	access, err := ContextAccess(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}

	req := CompareFlagsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	if req.SourceEnvironmentId == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "source_environment_id is required")
	}
	sourceEnvironmentId, err := parseId(req.SourceEnvironmentId, "source_environment_id")
	if err != nil {
		return err
	}
	var differs bool
	switch req.Differs {
	case "", "false":
	case "true":
		differs = true
	default:
		return echo.NewHTTPError(http.StatusBadRequest, "differs must be true or false")
	}

	query := domain.CompareFlagsQuery{
		Access:              access,
		EnvironmentId:       environment.Id,
		SourceEnvironmentId: sourceEnvironmentId,
		Differs:             differs,
		Page:                page,
	}
	comparisons, err := h.flags.CompareFlags(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]FlagComparisonResponse, 0, len(comparisons.Items))
	for _, comparison := range comparisons.Items {
		response := FlagComparisonResponse{Source: newFlagResponse(comparison.Source)}
		if comparison.Target != nil {
			target := newFlagResponse(*comparison.Target)
			response.Target = &target
		}
		responses = append(responses, response)
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[FlagComparisonResponse]{Items: responses, NextCursor: comparisons.NextCursor}})
}

func (h *FlagHandler) Promote(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	access, err := ContextAccess(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}
	var req PromoteFlagsRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.SourceEnvironmentId == 0 || len(req.Flags) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "source_environment_id and flags are required")
	}
	if err := checkBodyIds("source_environment_id", req.SourceEnvironmentId); err != nil {
		return err
	}
	promotions := make([]domain.FlagPromotion, 0, len(req.Flags))
	for _, body := range req.Flags {
		if body.Key == "" || body.Version == 0 {
			return echo.NewHTTPError(http.StatusBadRequest, "each flag needs key and version")
		}
		promotions = append(promotions, domain.FlagPromotion{Key: body.Key, Version: body.Version, TargetVersion: body.TargetVersion})
	}

	command := domain.PromoteFlagsCommand{
		UserId:              userId,
		Access:              access,
		EnvironmentId:       environment.Id,
		SourceEnvironmentId: req.SourceEnvironmentId,
		Flags:               promotions,
	}
	flags, request, err := h.flags.PromoteFlags(c.Request().Context(), command)
	if err != nil {
		return err
	}
	if request != nil {
		return c.JSON(http.StatusAccepted, Response{Data: newChangeRequestResponse(*request)})
	}

	responses := make([]FlagResponse, 0, len(flags))
	for _, flag := range flags {
		responses = append(responses, newFlagResponse(flag))
	}
	return c.JSON(http.StatusOK, Response{Data: responses})
}

func (h *FlagHandler) Delete(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	environment, err := ContextEnvironment(c)
	if err != nil {
		return err
	}
	flagId, err := IdParam(c, "flagId")
	if err != nil {
		return err
	}

	command := domain.DeleteFlagCommand{UserId: userId, ProjectId: project.Id, EnvironmentId: environment.Id, FlagId: flagId}
	request, err := h.flags.DeleteFlag(c.Request().Context(), command)
	if err != nil {
		return err
	}
	if request != nil {
		return c.JSON(http.StatusAccepted, Response{Data: newChangeRequestResponse(*request)})
	}

	return c.JSON(http.StatusOK, Response{})
}

func newFlagResponse(flag domain.Flag) FlagResponse {
	return FlagResponse{
		Id:              flag.Id,
		EnvironmentId:   flag.EnvironmentId,
		Key:             flag.Key,
		Name:            flag.Name,
		Description:     flag.Description,
		Type:            flag.Type,
		Enabled:         flag.Enabled,
		Tags:            flag.Tags,
		Temporary:       flag.Temporary,
		Rules:           newFlagRuleBodies(flag.Rules),
		Rollout:         newFlagRolloutBody(flag.Rollout),
		StartsAt:        flag.StartsAt,
		EndsAt:          flag.EndsAt,
		ArchivedAt:      flag.ArchivedAt,
		LastEvaluatedAt: flag.LastEvaluatedAt,
		Version:         flag.Version,
		CreatedAt:       flag.CreatedAt,
		UpdatedAt:       flag.UpdatedAt,
	}
}

func newFlagSummaryResponse(flag domain.FlagSummary) FlagSummaryResponse {
	return FlagSummaryResponse{
		Id:            flag.Id,
		EnvironmentId: flag.EnvironmentId,
		Key:           flag.Key,
		Name:          flag.Name,
		Description:   flag.Description,
		Type:          flag.Type,
		Enabled:       flag.Enabled,
		Tags:          flag.Tags,
		Temporary:     flag.Temporary,
		Rollout:       newFlagRolloutBody(flag.Rollout),
		StartsAt:      flag.StartsAt,
		EndsAt:        flag.EndsAt,
		ArchivedAt:    flag.ArchivedAt,
	}
}

func newFlagVersionResponse(version domain.FlagVersionWithAuthor) FlagVersionResponse {
	return FlagVersionResponse{
		Version:     version.Version,
		Name:        version.Snapshot.Name,
		Description: version.Snapshot.Description,
		Rules:       newFlagRuleBodies(version.Snapshot.Rules),
		Rollout:     newFlagRolloutBody(version.Snapshot.Rollout),
		StartsAt:    version.Snapshot.StartsAt,
		EndsAt:      version.Snapshot.EndsAt,
		CreatedBy:   version.CreatedBy,
		CreatedAt:   version.CreatedAt,
	}
}

func newFlagTestResponse(test domain.FlagTest) FlagTestResponse {
	response := FlagTestResponse{Reason: test.Reason, Rules: make([]RuleResultBody, 0, len(test.Rules))}
	if test.RuleId != "" {
		response.RuleId = &test.RuleId
	}
	if test.Value != nil {
		response.Value = json.RawMessage(*test.Value)
	}
	for _, rule := range test.Rules {
		body := RuleResultBody{Id: rule.Id, Matched: rule.Matched}
		if rule.Err != nil {
			message := rule.Err.Error()
			body.Error = &message
		}
		response.Rules = append(response.Rules, body)
	}
	if test.Rollout != nil {
		evaluation := test.Rollout.Evaluation
		response.Rollout = &RolloutTestBody{Percentage: test.Rollout.Percentage, Included: evaluation.Included}
		if evaluation.Err != nil {
			message := evaluation.Err.Error()
			response.Rollout.Error = &message
		} else {
			response.Rollout.Bucket = &evaluation.Bucket
		}
	}
	return response
}

func newFlagRules(bodies []FlagRuleBody) []domain.FlagRule {
	rules := make([]domain.FlagRule, 0, len(bodies))
	for _, body := range bodies {
		rules = append(rules, domain.FlagRule{Id: body.Id, Expression: body.Expression, Value: string(body.Value)})
	}
	return rules
}

func newFlagRuleBodies(rules []domain.FlagRule) []FlagRuleBody {
	bodies := make([]FlagRuleBody, 0, len(rules))
	for _, rule := range rules {
		bodies = append(bodies, FlagRuleBody{Id: rule.Id, Expression: rule.Expression, Value: json.RawMessage(rule.Value)})
	}
	return bodies
}

func decodeFlagRollout(raw json.RawMessage) (*domain.FlagRollout, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var body FlagRolloutBody
	if err := decoder.Decode(&body); err != nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "invalid rollout: "+err.Error())
	}
	return &domain.FlagRollout{Type: body.Type, Config: newRolloutConfig(body.Config), StartsAt: body.StartsAt}, nil
}

func newFlagRolloutBody(rollout *domain.FlagRollout) *FlagRolloutBody {
	if rollout == nil {
		return nil
	}
	return &FlagRolloutBody{Type: rollout.Type, Config: newRolloutConfigBody(rollout.Config), StartsAt: rollout.StartsAt}
}
