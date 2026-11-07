package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type ProjectRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type ProjectResponse struct {
	Id             uint64     `json:"id"`
	Key            string     `json:"key"`
	Name           string     `json:"name"`
	Description    *string    `json:"description"`
	OrganizationId uint64     `json:"organization_id"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at"`
}

type ListProjectsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type ListOrganizationProjectsRequest struct {
	Cursor uint64 `query:"cursor"`
	Limit  int    `query:"limit"`
}

type ProjectHandler struct {
	projects port.ProjectService
}

func NewProjectHandler(projects port.ProjectService) *ProjectHandler {
	return &ProjectHandler{projects: projects}
}

func (h *ProjectHandler) Create(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	organization, err := ContextOrganization(c)
	if err != nil {
		return err
	}
	var req ProjectRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}

	command := domain.CreateProjectCommand{UserId: user.Id, OrganizationId: organization.Id, Name: req.Name, Description: req.Description}
	project, err := h.projects.CreateProject(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, Response{Data: newProjectResponse(project)})
}

func (h *ProjectHandler) List(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}

	req := ListProjectsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	projects, err := h.projects.ListProjects(c.Request().Context(), domain.ListProjectsQuery{UserId: user.Id, Page: page})
	if err != nil {
		return err
	}

	responses := make([]ProjectResponse, 0, len(projects.Items))
	for _, project := range projects.Items {
		responses = append(responses, newProjectResponse(project))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[ProjectResponse]{Items: responses, NextCursor: projects.NextCursor}})
}

func (h *ProjectHandler) ListInOrganization(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	organization, err := ContextOrganization(c)
	if err != nil {
		return err
	}

	req := ListOrganizationProjectsRequest{Limit: domain.DefaultPageLimit}
	if err := echo.BindQueryParams(c, &req); err != nil {
		return errInvalidPage.Wrap(err)
	}
	page, err := domain.NewPageRequest(req.Cursor, req.Limit)
	if err != nil {
		return err
	}

	query := domain.ListOrganizationProjectsQuery{UserId: user.Id, OrganizationId: organization.Id, Page: page}
	projects, err := h.projects.ListOrganizationProjects(c.Request().Context(), query)
	if err != nil {
		return err
	}

	responses := make([]ProjectResponse, 0, len(projects.Items))
	for _, project := range projects.Items {
		responses = append(responses, newProjectResponse(project))
	}
	return c.JSON(http.StatusOK, Response{Data: PageResponse[ProjectResponse]{Items: responses, NextCursor: projects.NextCursor}})
}

func (h *ProjectHandler) Get(c *echo.Context) error {
	project, err := ContextProject(c)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newProjectResponse(project)})
}

func (h *ProjectHandler) Update(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}
	var req ProjectRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}

	command := domain.UpdateProjectCommand{UserId: userId, ProjectId: project.Id, Name: req.Name, Description: req.Description}
	project, err = h.projects.UpdateProject(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newProjectResponse(project)})
}

func (h *ProjectHandler) Delete(c *echo.Context) error {
	userId, err := ContextUserId(c)
	if err != nil {
		return err
	}
	project, err := ContextProject(c)
	if err != nil {
		return err
	}

	command := domain.DeleteProjectCommand{UserId: userId, ProjectId: project.Id}
	if err := h.projects.DeleteProject(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func ContextProject(c *echo.Context) (domain.Project, error) {
	project, ok := c.Get("project").(domain.Project)
	if !ok {
		return domain.Project{}, domain.ErrNotFound
	}
	return project, nil
}

func newProjectResponse(project domain.Project) ProjectResponse {
	return ProjectResponse{
		Id:             project.Id,
		Key:            project.Key,
		Name:           project.Name,
		Description:    project.Description,
		OrganizationId: project.OrganizationId,
		CreatedAt:      project.CreatedAt,
		UpdatedAt:      project.UpdatedAt,
	}
}
