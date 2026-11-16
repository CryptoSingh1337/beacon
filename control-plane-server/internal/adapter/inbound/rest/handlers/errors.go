package handlers

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

var (
	errInvalidBody = echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	errInvalidPage = echo.NewHTTPError(http.StatusBadRequest, "invalid cursor or limit")
)

func statusFor(err error) int {
	switch {
	case errors.Is(err, domain.ErrInvalidRule), errors.Is(err, domain.ErrInvalidInput):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidData):
		return http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrInvalidCredentials), errors.Is(err, domain.ErrInvalidToken):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrUserLocked), errors.Is(err, domain.ErrEmailNotVerified), errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrEmailTaken), errors.Is(err, domain.ErrEnvironmentKeyTaken),
		errors.Is(err, domain.ErrEnvironmentChanged), errors.Is(err, domain.ErrEnvironmentProtected), errors.Is(err, domain.ErrChangeRequestNotPending),
		errors.Is(err, domain.ErrChangeRequestPending), errors.Is(err, domain.ErrAlreadyMember), errors.Is(err, domain.ErrInvitationPending),
		errors.Is(err, domain.ErrLastOwner), errors.Is(err, domain.ErrFlagKeyTaken), errors.Is(err, domain.ErrFlagChanged),
		errors.Is(err, domain.ErrFlagArchived), errors.Is(err, domain.ErrFlagEnabled), errors.Is(err, domain.ErrFlagTypeDiffers),
		errors.Is(err, domain.ErrRoleNameTaken), errors.Is(err, domain.ErrPolicyNameTaken),
		errors.Is(err, domain.ErrPolicyChanged), errors.Is(err, domain.ErrRoleChanged),
		errors.Is(err, domain.ErrMemberChanged), errors.Is(err, domain.ErrRoleInUse), errors.Is(err, domain.ErrPolicyInUse),
		errors.Is(err, domain.ErrAlreadyOrganizationMember), errors.Is(err, domain.ErrLastOrganizationOwner),
		errors.Is(err, domain.ErrAttributePathTaken), errors.Is(err, domain.ErrAttributePathConflict),
		errors.Is(err, domain.ErrAttributeChanged), errors.Is(err, domain.ErrTooManyAttributes),
		errors.Is(err, domain.ErrRolloutStrategyNameTaken), errors.Is(err, domain.ErrRolloutStrategyChanged),
		errors.Is(err, domain.ErrSegmentKeyTaken), errors.Is(err, domain.ErrSegmentChanged), errors.Is(err, domain.ErrSegmentInUse),
		errors.Is(err, domain.ErrTotpEnabled), errors.Is(err, domain.ErrTotpDisabled),
		errors.Is(err, domain.ErrIdentityLinked), errors.Is(err, domain.ErrAccountChanged), errors.Is(err, domain.ErrConcurrentChange):
		return http.StatusConflict
	case errors.Is(err, domain.ErrTooManyAttempts), errors.Is(err, domain.ErrTooManyCodeAttempts), errors.Is(err, domain.ErrTooManyInvitations):
		return http.StatusTooManyRequests
	case errors.Is(err, domain.ErrDatabaseBusy), errors.Is(err, domain.ErrDatabaseUnreachable), errors.Is(err, domain.ErrDistributionUnreachable),
		errors.Is(err, domain.ErrDistributionDisabled):
		return http.StatusServiceUnavailable
	}
	if status := echo.StatusCode(err); status != 0 {
		return status
	}
	return http.StatusInternalServerError
}

func ErrorHandler(c *echo.Context, err error) {
	if response, _ := echo.UnwrapResponse(c.Response()); response != nil && response.Committed {
		return
	}
	if oauthErr, ok := errors.AsType[domain.OAuthError](err); ok {
		writeOAuthError(c, oauthErr)
		return
	}
	status, message := statusFor(err), err.Error()
	if httpErr, ok := errors.AsType[*echo.HTTPError](err); ok {
		message = httpErr.Message
	}
	if status == http.StatusInternalServerError {
		message = "internal server error"
	}
	_ = c.JSON(status, Response{Error: &Error{Message: message}})
}

func writeOAuthError(c *echo.Context, err domain.OAuthError) {
	status := http.StatusBadRequest
	if err.Code == domain.OAuthInvalidClient {
		status = http.StatusUnauthorized
		if _, _, basic := c.Request().BasicAuth(); basic {
			c.Response().Header().Set(echo.HeaderWWWAuthenticate, `Basic realm="beacon"`)
		}
	}
	_ = c.JSON(status, OAuthErrorResponse{Error: err.Code, Description: err.Description})
}
