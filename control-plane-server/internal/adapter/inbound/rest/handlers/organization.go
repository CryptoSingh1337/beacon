package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type OrganizationRequest struct {
	Name string `json:"name"`
}

type OrganizationResponse struct {
	Id        uint64     `json:"id"`
	Key       string     `json:"key"`
	Name      string     `json:"name"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type OrganizationWithRoleResponse struct {
	OrganizationResponse
	Role domain.OrganizationRole `json:"role"`
}

type ListOrganizationsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type OrganizationHandler struct {
	organizations port.OrganizationService
}

func NewOrganizationHandler(organizations port.OrganizationService) *OrganizationHandler {
	return &OrganizationHandler{organizations: organizations}
}

func (h *OrganizationHandler) Create(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	var req OrganizationRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody
	}
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}

	command := domain.CreateOrganizationCommand{UserId: user.Id, Name: req.Name}
	organization, err := h.organizations.CreateOrganization(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, Response{Data: newOrganizationResponse(organization)})
}

func (h *OrganizationHandler) List(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}

	req := ListOrganizationsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	organizations, err := h.organizations.ListOrganizations(c.Request().Context(), domain.ListOrganizationsQuery{UserId: user.Id, Page: page})
	if err != nil {
		return err
	}

	responses := make([]OrganizationWithRoleResponse, 0, len(organizations.Items))
	for _, organization := range organizations.Items {
		responses = append(responses, OrganizationWithRoleResponse{
			OrganizationResponse: OrganizationResponse{
				Id:        organization.Id,
				Key:       organization.Key,
				Name:      organization.Name,
				CreatedAt: organization.CreatedAt,
				UpdatedAt: organization.UpdatedAt,
			},
			Role: organization.Role,
		})
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[OrganizationWithRoleResponse]{Items: responses, NextCursor: organizations.NextCursor}})
}

func (h *OrganizationHandler) Get(c *echo.Context) error {
	organization, err := ContextOrganization(c)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newOrganizationResponse(organization)})
}

func (h *OrganizationHandler) Update(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	organization, err := ContextOrganization(c)
	if err != nil {
		return err
	}
	var req OrganizationRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody
	}
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}

	command := domain.UpdateOrganizationCommand{UserId: user.Id, OrganizationId: organization.Id, Name: req.Name}
	organization, err = h.organizations.UpdateOrganization(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newOrganizationResponse(organization)})
}

func (h *OrganizationHandler) Delete(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	organization, err := ContextOrganization(c)
	if err != nil {
		return err
	}

	command := domain.DeleteOrganizationCommand{UserId: user.Id, OrganizationId: organization.Id}
	if err := h.organizations.DeleteOrganization(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func ContextOrganization(c *echo.Context) (domain.Organization, error) {
	organization, ok := c.Get("organization").(domain.Organization)
	if !ok {
		return domain.Organization{}, domain.ErrNotFound
	}
	return organization, nil
}

func newOrganizationResponse(organization domain.Organization) OrganizationResponse {
	return OrganizationResponse{
		Id:        organization.Id,
		Key:       organization.Key,
		Name:      organization.Name,
		CreatedAt: organization.CreatedAt,
		UpdatedAt: organization.UpdatedAt,
	}
}
