package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type StartTotpSetupRequest struct {
	Password string `json:"password"`
}

type EnableTotpRequest struct {
	Code string `json:"code"`
}

type DisableTotpRequest struct {
	Code string `json:"code"`
}

type TotpStatusResponse struct {
	Enabled           bool `json:"enabled"`
	RecoveryCodesLeft int  `json:"recovery_codes_left"`
}

type TotpSetupResponse struct {
	Secret string `json:"secret"`
	Uri    string `json:"uri"`
	QrCode string `json:"qr_code"`
}

type RecoveryCodesResponse struct {
	RecoveryCodes []string `json:"recovery_codes"`
}

type TotpHandler struct {
	totp port.TotpService
}

func NewTotpHandler(totp port.TotpService) *TotpHandler {
	return &TotpHandler{totp: totp}
}

func (h *TotpHandler) GetStatus(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	status, err := h.totp.GetTotpStatus(c.Request().Context(), domain.GetTotpStatusQuery{UserId: user.Id})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, Response{Data: TotpStatusResponse{Enabled: status.Enabled, RecoveryCodesLeft: status.RecoveryCodesLeft}})
}

func (h *TotpHandler) StartSetup(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	var req StartTotpSetupRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}

	command := domain.StartTotpSetupCommand{UserId: user.Id, Email: user.Email, HasPassword: user.Password != nil, Password: req.Password, Ip: c.RealIP()}
	setup, err := h.totp.StartTotpSetup(c.Request().Context(), command)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, Response{Data: TotpSetupResponse{Secret: setup.Secret, Uri: setup.Uri, QrCode: setup.QrCode}})
}

func (h *TotpHandler) Enable(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	var req EnableTotpRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Code == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "code is required")
	}

	command := domain.EnableTotpCommand{UserId: user.Id, Name: user.Name, Email: user.Email, Code: req.Code}
	codes, err := h.totp.EnableTotp(c.Request().Context(), command)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, Response{Data: RecoveryCodesResponse{RecoveryCodes: codes}})
}

func (h *TotpHandler) Disable(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	var req DisableTotpRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Code == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "code is required")
	}

	command := domain.DisableTotpCommand{UserId: user.Id, Name: user.Name, Email: user.Email, Code: req.Code}
	if err := h.totp.DisableTotp(c.Request().Context(), command); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, Response{})
}
