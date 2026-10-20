package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/server/internal/core/port"
)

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

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type UserResponse struct {
	Id              uint64     `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Image           string     `json:"image"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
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
		return ErrorResponse(c, http.StatusBadRequest, "invalid request body")
	}
	if req.Name == "" || req.Email == "" || req.Password == "" {
		return ErrorResponse(c, http.StatusBadRequest, "name, email and password are required")
	}

	command := domain.SignUpCommand{Name: req.Name, Email: req.Email, Password: req.Password}
	user, err := h.auth.SignUp(c.Request().Context(), command)
	if err != nil {
		return DomainErrorResponse(c, err)
	}

	return c.JSON(http.StatusCreated, CreateResponse(newUserResponse(user), nil))
}

func (h *AuthHandler) CurrentUser(c *echo.Context) error {
	userId, ok := c.Get("user").(uint64)
	if !ok {
		return DomainErrorResponse(c, domain.ErrInvalidToken)
	}

	user, err := h.auth.CurrentUser(c.Request().Context(), domain.CurrentUserQuery{UserId: userId})
	if err != nil {
		return DomainErrorResponse(c, err)
	}

	return c.JSON(http.StatusOK, CreateResponse(newUserResponse(user), nil))
}

func (h *AuthHandler) SignIn(c *echo.Context) error {
	var req SignInRequest
	if err := c.Bind(&req); err != nil {
		return ErrorResponse(c, http.StatusBadRequest, "invalid request body")
	}
	if req.Email == "" || req.Password == "" {
		return ErrorResponse(c, http.StatusBadRequest, "email and password are required")
	}

	query := domain.SignInQuery{Email: req.Email, Password: req.Password}
	access, refresh, err := h.auth.SignIn(c.Request().Context(), query)
	return tokenResponse(c, access, refresh, err)
}

func (h *AuthHandler) SignInWithGoogle(c *echo.Context) error {
	var req GoogleSignInRequest
	if err := c.Bind(&req); err != nil {
		return ErrorResponse(c, http.StatusBadRequest, "invalid request body")
	}
	if req.IdToken == "" {
		return ErrorResponse(c, http.StatusBadRequest, "id_token is required")
	}

	command := domain.GoogleSignInCommand{IdToken: req.IdToken}
	access, refresh, err := h.auth.SignInWithGoogle(c.Request().Context(), command)
	return tokenResponse(c, access, refresh, err)
}

func (h *AuthHandler) RefreshToken(c *echo.Context) error {
	var req RefreshTokenRequest
	if err := c.Bind(&req); err != nil {
		return ErrorResponse(c, http.StatusBadRequest, "invalid request body")
	}
	if req.RefreshToken == "" {
		return ErrorResponse(c, http.StatusBadRequest, "refresh_token is required")
	}

	query := domain.RefreshTokenQuery{RefreshToken: req.RefreshToken}
	access, refresh, err := h.auth.RefreshToken(c.Request().Context(), query)
	return tokenResponse(c, access, refresh, err)
}

func tokenResponse(c *echo.Context, access string, refresh string, err error) error {
	if err != nil {
		return DomainErrorResponse(c, err)
	}
	return c.JSON(http.StatusOK, CreateResponse(TokenResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
	}, nil))
}

func newUserResponse(user domain.User) UserResponse {
	return UserResponse{
		Id:              user.Id,
		Name:            user.Name,
		Email:           user.Email,
		Image:           user.Image,
		EmailVerifiedAt: user.EmailVerifiedAt,
		CreatedAt:       user.CreatedAt,
	}
}
