package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const UserApiKeyContextKey = "user_api_key"

type SignUpRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SignInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type GoogleSignInRequest struct {
	IdToken string `json:"id_token"`
}

type SignInWithCodeRequest struct {
	MfaToken string `json:"mfa_token"`
	Code     string `json:"code"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type VerifyEmailRequest struct {
	Token string `json:"token"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type UpdateProfileRequest struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}

type UserResponse struct {
	Id              uint64     `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Image           string     `json:"image"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	HasPassword     bool       `json:"has_password"`
	CreatedAt       time.Time  `json:"created_at"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
}

type MfaChallengeResponse struct {
	MfaToken string `json:"mfa_token"`
}

type AuthHandler struct {
	auth port.AuthService
}

func NewAuthHandler(auth port.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) SignUp(c *echo.Context) error {
	var req SignUpRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Name == "" || req.Email == "" || req.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name, email and password are required")
	}

	command := domain.SignUpCommand{Name: req.Name, Email: req.Email, Password: req.Password}
	user, err := h.auth.SignUp(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, Response{Data: newUserResponse(user)})
}

func (h *AuthHandler) CurrentUser(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, Response{Data: newUserResponse(user)})
}

func (h *AuthHandler) UpdateProfile(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	var req UpdateProfileRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}

	command := domain.UpdateProfileCommand{UserId: user.Id, CurrentName: user.Name, Name: req.Name, Image: req.Image}
	user, err = h.auth.UpdateProfile(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newUserResponse(user)})
}

func (h *AuthHandler) SignIn(c *echo.Context) error {
	var req SignInRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Email == "" || req.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "email and password are required")
	}

	query := domain.SignInQuery{Email: req.Email, Password: req.Password, Ip: c.RealIP()}
	result, err := h.auth.SignIn(c.Request().Context(), query)
	return signInResponse(c, result, err)
}

func (h *AuthHandler) SignInWithGoogle(c *echo.Context) error {
	var req GoogleSignInRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.IdToken == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "id_token is required")
	}

	command := domain.GoogleSignInCommand{IdToken: req.IdToken}
	result, err := h.auth.SignInWithGoogle(c.Request().Context(), command)
	return signInResponse(c, result, err)
}

func (h *AuthHandler) SignInWithCode(c *echo.Context) error {
	var req SignInWithCodeRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.MfaToken == "" || req.Code == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "mfa_token and code are required")
	}

	command := domain.SignInWithCodeCommand{MfaToken: req.MfaToken, Code: req.Code}
	access, refresh, err := h.auth.SignInWithCode(c.Request().Context(), command)
	return tokenResponse(c, access, refresh, err)
}

func (h *AuthHandler) RefreshToken(c *echo.Context) error {
	var req RefreshTokenRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.RefreshToken == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "refresh_token is required")
	}

	query := domain.RefreshTokenQuery{RefreshToken: req.RefreshToken}
	access, refresh, err := h.auth.RefreshToken(c.Request().Context(), query)
	return tokenResponse(c, access, refresh, err)
}

func (h *AuthHandler) VerifyEmail(c *echo.Context) error {
	var req VerifyEmailRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Token == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "token is required")
	}

	command := domain.VerifyEmailCommand{Token: req.Token}
	user, err := h.auth.VerifyEmail(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newUserResponse(user)})
}

func (h *AuthHandler) ForgotPassword(c *echo.Context) error {
	var req ForgotPasswordRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Email == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "email is required")
	}

	command := domain.ForgotPasswordCommand{Email: req.Email}
	if err := h.auth.ForgotPassword(c.Request().Context(), command); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func (h *AuthHandler) ResetPassword(c *echo.Context) error {
	var req ResetPasswordRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.Token == "" || req.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "token and password are required")
	}

	command := domain.ResetPasswordCommand{Token: req.Token, Password: req.Password}
	user, err := h.auth.ResetPassword(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{Data: newUserResponse(user)})
}

func (h *AuthHandler) ChangePassword(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	var req ChangePasswordRequest
	if err := c.Bind(&req); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if req.CurrentPassword == "" || req.NewPassword == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "current_password and new_password are required")
	}

	command := domain.ChangePasswordCommand{Email: user.Email, CurrentPassword: req.CurrentPassword, NewPassword: req.NewPassword, Ip: c.RealIP()}
	access, refresh, err := h.auth.ChangePassword(c.Request().Context(), command)
	return tokenResponse(c, access, refresh, err)
}

func (h *AuthHandler) SignOutAll(c *echo.Context) error {
	user, err := ContextUser(c)
	if err != nil {
		return err
	}
	if err := h.auth.SignOutAll(c.Request().Context(), domain.SignOutAllCommand{UserId: user.Id}); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, Response{})
}

func ContextUser(c *echo.Context) (domain.User, error) {
	switch principal := c.Get("user").(type) {
	case domain.User:
		return principal, nil
	case domain.AuthenticatedApiKey:
		return domain.User{}, fmt.Errorf("%w: project API keys can't call this route", domain.ErrForbidden)
	}
	return domain.User{}, domain.ErrInvalidToken
}

func ContextUserId(c *echo.Context) (uint64, error) {
	if apiKey, ok := ContextApiKey(c); ok {
		return apiKey.CreatedBy, nil
	}
	user, err := ContextUser(c)
	return user.Id, err
}

func ContextApiKey(c *echo.Context) (domain.AuthenticatedApiKey, bool) {
	apiKey, ok := c.Get("user").(domain.AuthenticatedApiKey)
	return apiKey, ok
}

func ContextUserApiKey(c *echo.Context) (domain.UserApiKey, bool) {
	apiKey, ok := c.Get(UserApiKeyContextKey).(domain.UserApiKey)
	return apiKey, ok
}

func tokenResponse(c *echo.Context, access string, refresh string, err error) error {
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, Response{Data: TokenResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
	}})
}

func signInResponse(c *echo.Context, result domain.SignInResult, err error) error {
	if err != nil {
		return err
	}
	if result.MfaToken != "" {
		return c.JSON(http.StatusOK, Response{Data: MfaChallengeResponse{MfaToken: result.MfaToken}})
	}
	return tokenResponse(c, result.AccessToken, result.RefreshToken, nil)
}

func newUserResponse(user domain.User) UserResponse {
	return UserResponse{
		Id:              user.Id,
		Name:            user.Name,
		Email:           user.Email,
		Image:           user.Image,
		EmailVerifiedAt: user.EmailVerifiedAt,
		HasPassword:     user.Password != nil,
		CreatedAt:       user.CreatedAt,
	}
}
