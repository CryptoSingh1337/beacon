package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type DeleteAccountRequest struct {
	Code string `json:"code"`
}

type AccountDeletionResponse struct {
	Organizations []SoleOwnedOrganizationResponse `json:"organizations"`
}

type SoleOwnedOrganizationResponse struct {
	Id           uint64 `json:"id"`
	Key          string `json:"key"`
	Name         string `json:"name"`
	MemberCount  int    `json:"member_count"`
	ProjectCount int    `json:"project_count"`
}

type AccountHandler struct {
	account port.AccountService
}

func NewAccountHandler(account port.AccountService) *AccountHandler {
	return &AccountHandler{account: account}
}

func (h *AccountHandler) GetDeletion(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	organizations, err := h.account.GetAccountDeletion(c.Request().Context(), domain.GetAccountDeletionQuery{UserId: user.Id})
	if err != nil {
		return err
	}

	response := AccountDeletionResponse{Organizations: make([]SoleOwnedOrganizationResponse, 0, len(organizations))}
	for _, organization := range organizations {
		response.Organizations = append(response.Organizations, newSoleOwnedOrganizationResponse(organization))
	}
	return c.JSON(http.StatusOK, Response{Data: response})
}

func newSoleOwnedOrganizationResponse(organization domain.OrganizationWithCounts) SoleOwnedOrganizationResponse {
	return SoleOwnedOrganizationResponse{
		Id:           organization.Id,
		Key:          organization.Key,
		Name:         organization.Name,
		MemberCount:  organization.MemberCount,
		ProjectCount: organization.ProjectCount,
	}
}

func (h *AccountHandler) Delete(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	var req DeleteAccountRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}

	command := domain.DeleteAccountCommand{UserId: user.Id, Code: req.Code}
	if err := h.account.DeleteAccount(c.Request().Context(), command); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, Response{})
}
