package rest

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/inbound/rest/handlers"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const authRequestsPerMinute = 10

func RegisterRoutes(e *echo.Echo, services port.Services, versionHeader string) {
	v1 := func(handler echo.HandlerFunc) echo.HandlerFunc {
		return versioned(versionHeader, map[string]echo.HandlerFunc{"1.0": handler})
	}

	e.GET("/healthz", handlers.Health)

	evaluator := handlers.NewEvaluatorHandler(services.EvaluatorService)
	e.POST("/evaluate", v1(evaluator.Evaluate))

	authLimit := RateLimitMiddleware(authRequestsPerMinute)
	auth := handlers.NewAuthHandler(services.AuthService)
	e.POST("/sign-up", v1(auth.SignUp), authLimit)
	e.POST("/sign-in", v1(auth.SignIn), authLimit)
	e.POST("/sign-in/google", v1(auth.SignInWithGoogle))
	e.POST("/refresh-token", v1(auth.RefreshToken))
	e.POST("/verify-email", v1(auth.VerifyEmail))
	e.POST("/forgot-password", v1(auth.ForgotPassword), authLimit)
	e.POST("/reset-password", v1(auth.ResetPassword))
	e.POST("/change-password", v1(auth.ChangePassword))
	e.POST("/sign-out-all", v1(auth.SignOutAll))
	e.GET("/me", v1(auth.CurrentUser))

	userApiKeys := handlers.NewUserApiKeyHandler(services.UserApiKeyService)
	e.POST("/me/api-keys", v1(userApiKeys.Create))
	e.GET("/me/api-keys", v1(userApiKeys.List))
	e.DELETE("/me/api-keys/:apiKeyId", v1(userApiKeys.Delete))

	can := func(permission string) echo.MiddlewareFunc {
		return RequirePermission(services.ProjectService, services.EnvironmentService, services.AuthorizationService, permission)
	}
	projects := handlers.NewProjectHandler(services.ProjectService)
	e.POST("/projects", v1(projects.Create))
	e.GET("/projects", v1(projects.List))
	e.GET("/projects/:projectKey", v1(projects.Get), can(domain.ProjectRead))
	e.PUT("/projects/:projectKey", v1(projects.Update), can(domain.ProjectUpdate))
	e.DELETE("/projects/:projectKey", v1(projects.Delete), can(domain.ProjectDelete))

	access := handlers.NewAccessHandler(services.AuthorizationService)
	e.GET("/projects/access", v1(access.List))
	e.GET("/projects/:projectKey/access", v1(access.Get), can(domain.ProjectRead))
	e.GET("/permissions", v1(access.ListPermissions))

	environments := handlers.NewEnvironmentHandler(services.EnvironmentService)
	e.POST("/projects/:projectKey/environments", v1(environments.Create), can(domain.EnvironmentCreate))
	e.GET("/projects/:projectKey/environments", v1(environments.List), can(domain.ProjectRead))
	e.PUT("/projects/:projectKey/environments/:environmentId", v1(environments.Update), can(domain.EnvironmentUpdate))
	e.DELETE("/projects/:projectKey/environments/:environmentId", v1(environments.Delete), can(domain.EnvironmentDelete))

	flags := handlers.NewFlagHandler(services.FlagService)
	e.POST("/projects/:projectKey/environments/:environmentId/flags", v1(flags.Create), can(domain.FlagCreate))
	e.GET("/projects/:projectKey/environments/:environmentId/flags", v1(flags.List), can(domain.EnvironmentRead))
	e.GET("/projects/:projectKey/environments/:environmentId/flags/:flagId", v1(flags.Get), can(domain.EnvironmentRead))
	e.PUT("/projects/:projectKey/environments/:environmentId/flags/:flagId", v1(flags.Update), can(domain.FlagUpdate))
	e.DELETE("/projects/:projectKey/environments/:environmentId/flags/:flagId", v1(flags.Delete), can(domain.FlagDelete))

	invitations := handlers.NewInvitationHandler(services.InvitationService)
	e.POST("/projects/:projectKey/invitations", v1(invitations.Create), can(domain.MemberInvite))
	e.GET("/projects/:projectKey/invitations", v1(invitations.List), can(domain.MemberInvite))
	e.DELETE("/projects/:projectKey/invitations/:invitationId", v1(invitations.Delete), can(domain.MemberInvite))
	e.POST("/accept-invitation", v1(invitations.Accept))

	members := handlers.NewMemberHandler(services.MemberService)
	e.GET("/projects/:projectKey/members", v1(members.List), can(domain.ProjectRead))
	e.PUT("/projects/:projectKey/members/:userId", v1(members.UpdateRole), can(domain.MemberUpdate))
	e.DELETE("/projects/:projectKey/members/:userId", v1(members.Remove), can(domain.MemberRemove))
	e.POST("/projects/:projectKey/members/:userId/permissions", v1(members.AddPermissions), can(domain.MemberUpdate))
	e.DELETE("/projects/:projectKey/members/:userId/permissions", v1(members.RemovePermissions), can(domain.MemberUpdate))
	e.PUT("/projects/:projectKey/members/:userId/environments/:environmentId", v1(members.SetEnvironmentRole), can(domain.MemberUpdate))
	e.DELETE("/projects/:projectKey/members/:userId/environments/:environmentId", v1(members.RemoveEnvironmentRole), can(domain.MemberUpdate))
	e.POST("/projects/:projectKey/members/:userId/environments/:environmentId/permissions", v1(members.AddEnvironmentPermissions), can(domain.MemberUpdate))
	e.DELETE("/projects/:projectKey/members/:userId/environments/:environmentId/permissions", v1(members.RemoveEnvironmentPermissions), can(domain.MemberUpdate))

	apiKeys := handlers.NewApiKeyHandler(services.ApiKeyService)
	e.POST("/projects/:projectKey/api-keys", v1(apiKeys.Create), can(domain.ApiKeyCreate))
	e.GET("/projects/:projectKey/api-keys", v1(apiKeys.List), can(domain.ApiKeyRead))
	e.DELETE("/projects/:projectKey/api-keys/:apiKeyId", v1(apiKeys.Delete), can(domain.ApiKeyRevoke))
}

func versioned(header string, byVersion map[string]echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		handler, ok := byVersion[c.Request().Header.Get(header)]
		if !ok {
			return echo.NewHTTPError(http.StatusBadRequest, "Unsupported API version")
		}
		return handler(c)
	}
}
