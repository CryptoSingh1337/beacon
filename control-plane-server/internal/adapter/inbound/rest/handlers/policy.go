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

type PolicyDocumentBody struct {
	Schema     string          `json:"schema"`
	Statements []StatementBody `json:"statements"`
}

type StatementBody struct {
	Effect    domain.Effect `json:"effect"`
	Actions   []string      `json:"actions"`
	Resources []string      `json:"resources"`
}

type CreatePolicyRequest struct {
	Name        string          `json:"name"`
	Description *string         `json:"description"`
	Document    json.RawMessage `json:"document"`
}

type UpdatePolicyRequest struct {
	Version     uint64          `json:"version"`
	Name        string          `json:"name"`
	Description *string         `json:"description"`
	Document    json.RawMessage `json:"document"`
}

type PolicyResponse struct {
	Id          uint64             `json:"id"`
	ProjectId   *uint64            `json:"project_id"`
	Name        string             `json:"name"`
	Description *string            `json:"description"`
	Document    PolicyDocumentBody `json:"document"`
	Version     uint64             `json:"version"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   *time.Time         `json:"updated_at"`
}

type ListPoliciesRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type PolicyHandler struct {
	policies port.PolicyService
}

func NewPolicyHandler(policies port.PolicyService) *PolicyHandler {
	return &PolicyHandler{policies: policies}
}

func (h *PolicyHandler) List(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}

	req := ListPoliciesRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	policies, err := h.policies.ListPolicies(c.Request().Context(), domain.ListPoliciesQuery{ProjectId: project.Id, Page: page})
	if err != nil {
		return err
	}

	responses := make([]PolicyResponse, 0, len(policies.Items))
	for _, policy := range policies.Items {
		responses = append(responses, newPolicyResponse(policy))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[PolicyResponse]{Items: responses, NextCursor: policies.NextCursor}})
}

func (h *PolicyHandler) Create(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	var req CreatePolicyRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Name == "" || len(req.Document) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "name and document are required")
	}
	document, err := decodePolicyDocument(req.Document)
	if err != nil {
		return err
	}

	command := domain.CreatePolicyCommand{
		UserId:      userId,
		ProjectId:   project.Id,
		ProjectKey:  project.Key,
		Name:        req.Name,
		Description: req.Description,
		Document:    document,
	}
	policy, err := h.policies.CreatePolicy(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, Response{Data: newPolicyResponse(policy)})
}

func (h *PolicyHandler) Update(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	policyId, err := IdParam(c, "policyId")
	if err != nil {
		return err
	}
	var req UpdatePolicyRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Version == 0 || req.Name == "" || len(req.Document) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "version, name and document are required")
	}
	document, err := decodePolicyDocument(req.Document)
	if err != nil {
		return err
	}

	command := domain.UpdatePolicyCommand{
		UserId:      userId,
		ProjectId:   project.Id,
		ProjectKey:  project.Key,
		PolicyId:    policyId,
		Version:     req.Version,
		Name:        req.Name,
		Description: req.Description,
		Document:    document,
	}
	policy, err := h.policies.UpdatePolicy(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newPolicyResponse(policy)})
}

func (h *PolicyHandler) Delete(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	policyId, err := IdParam(c, "policyId")
	if err != nil {
		return err
	}

	command := domain.DeletePolicyCommand{UserId: userId, ProjectId: project.Id, PolicyId: policyId}
	if err := h.policies.DeletePolicy(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func decodePolicyDocument(raw json.RawMessage) (domain.PolicyDocument, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var body PolicyDocumentBody
	if err := decoder.Decode(&body); err != nil {
		return domain.PolicyDocument{}, echo.NewHTTPError(http.StatusBadRequest, "invalid document: "+err.Error())
	}
	statements := make([]domain.Statement, 0, len(body.Statements))
	for _, statement := range body.Statements {
		statements = append(statements, domain.Statement{Effect: statement.Effect, Actions: statement.Actions, Resources: statement.Resources})
	}
	return domain.PolicyDocument{Schema: body.Schema, Statements: statements}, nil
}

func newPolicyDocumentBody(document domain.PolicyDocument) PolicyDocumentBody {
	statements := make([]StatementBody, 0, len(document.Statements))
	for _, statement := range document.Statements {
		statements = append(statements, StatementBody{Effect: statement.Effect, Actions: statement.Actions, Resources: statement.Resources})
	}
	return PolicyDocumentBody{Schema: document.Schema, Statements: statements}
}

func newPolicyResponse(policy domain.Policy) PolicyResponse {
	return PolicyResponse{
		Id:          policy.Id,
		ProjectId:   policy.ProjectId,
		Name:        policy.Name,
		Description: policy.Description,
		Document:    newPolicyDocumentBody(policy.Document),
		Version:     policy.Version,
		CreatedAt:   policy.CreatedAt,
		UpdatedAt:   policy.UpdatedAt,
	}
}
