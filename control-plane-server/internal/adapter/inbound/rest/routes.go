package rest

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/inbound/mcp"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/inbound/rest/handlers"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const (
	authRequestsPerMinute        = 10
	evaluateRequestsPerMinute    = 60
	clientRegistrationsPerMinute = 20
)

func RegisterRoutes(e *echo.Echo, services port.Services, versionHeader string, oauthServer handlers.OAuthServer) {
	v1 := func(handler echo.HandlerFunc) echo.HandlerFunc {
		return versioned(versionHeader, map[string]echo.HandlerFunc{"1.0": handler})
	}

	health := handlers.NewHealthHandler(services.HealthService)
	e.GET("/healthz", health.Check)
	e.POST(mcp.Path, echo.WrapHandler(mcp.NewHandler(e, versionHeader)))

	evaluator := handlers.NewEvaluatorHandler(services.EvaluatorService)
	e.POST("/evaluate", v1(evaluator.Evaluate), RateLimitMiddleware(evaluateRequestsPerMinute))

	authLimit := RateLimitMiddleware(authRequestsPerMinute)
	auth := handlers.NewAuthHandler(services.AuthService)
	e.POST("/sign-up", v1(auth.SignUp), authLimit)
	e.POST("/sign-in", v1(auth.SignIn), authLimit)
	e.POST("/sign-in/google", v1(auth.SignInWithGoogle), authLimit)
	e.POST("/sign-in/mfa", v1(auth.SignInWithCode), authLimit)
	e.POST("/refresh-token", v1(auth.RefreshToken))
	e.POST("/verify-email", v1(auth.VerifyEmail))
	e.POST("/forgot-password", v1(auth.ForgotPassword), authLimit)
	e.POST("/reset-password", v1(auth.ResetPassword))
	e.POST("/change-password", v1(auth.ChangePassword), SessionOnly)
	e.POST("/sign-out-all", v1(auth.SignOutAll), SessionOnly)
	e.GET("/me", v1(auth.CurrentUser))
	e.PUT("/me", v1(auth.UpdateProfile), SessionOnly)

	totp := handlers.NewTotpHandler(services.TotpService)
	e.GET("/me/totp", v1(totp.GetStatus), SessionOnly)
	e.POST("/me/totp/setup", v1(totp.StartSetup), SessionOnly)
	e.POST("/me/totp/enable", v1(totp.Enable), SessionOnly)
	e.POST("/me/totp/disable", v1(totp.Disable), SessionOnly)

	account := handlers.NewAccountHandler(services.AccountService)
	e.GET("/me/deletion", v1(account.GetDeletion), SessionOnly)
	e.DELETE("/me", v1(account.Delete), SessionOnly)

	userApiKeys := handlers.NewUserApiKeyHandler(services.UserApiKeyService)
	e.POST("/me/api-keys", v1(userApiKeys.Create), SessionOnly)
	e.GET("/me/api-keys", v1(userApiKeys.List), SessionOnly)
	e.DELETE("/me/api-keys/:apiKeyId", v1(userApiKeys.Delete), SessionOnly)

	oauth := handlers.NewOAuthHandler(services.OAuthService, oauthServer)
	e.GET("/.well-known/oauth-protected-resource", oauth.ProtectedResource)
	e.GET("/.well-known/oauth-protected-resource/mcp", oauth.ProtectedResource)
	e.GET("/.well-known/oauth-authorization-server", oauth.AuthorizationServer)
	e.POST("/oauth/register", oauth.Register, RateLimitMiddleware(clientRegistrationsPerMinute))
	e.POST("/oauth/token", oauth.Token)
	e.GET("/oauth/authorize", v1(oauth.CheckAuthorization), SessionOnly)
	e.POST("/oauth/authorize", v1(oauth.Authorize), SessionOnly)
	e.GET("/me/oauth-grants", v1(oauth.ListGrants), SessionOnly)
	e.DELETE("/me/oauth-grants/:grantId", v1(oauth.RevokeGrant), SessionOnly)

	can := func(action string) echo.MiddlewareFunc {
		return RequirePermission(services.AuthorizationService, action)
	}
	orgCan := func(action string) echo.MiddlewareFunc {
		return RequireOrganizationPermission(services.OrganizationService, services.AuthorizationService, action)
	}
	organizations := handlers.NewOrganizationHandler(services.OrganizationService)
	e.POST("/organizations", v1(organizations.Create))
	e.GET("/organizations", v1(organizations.List))
	e.GET("/organizations/:orgKey", v1(organizations.Get), orgCan(domain.OrganizationRead))
	e.PUT("/organizations/:orgKey", v1(organizations.Update), orgCan(domain.OrganizationUpdate))
	e.DELETE("/organizations/:orgKey", v1(organizations.Delete), orgCan(domain.OrganizationDelete))

	organizationMembers := handlers.NewOrganizationMemberHandler(services.OrganizationMemberService)
	e.GET("/organizations/:orgKey/members", v1(organizationMembers.List), orgCan(domain.OrganizationRead))
	e.PUT("/organizations/:orgKey/members/:userId", v1(organizationMembers.SetRole), SessionOnly, orgCan(domain.OrganizationMemberManage))
	e.DELETE("/organizations/:orgKey/members/:userId", v1(organizationMembers.Remove), orgCan(domain.OrganizationMemberManage))
	e.DELETE("/organizations/:orgKey/members/me", v1(organizationMembers.Leave), orgCan(domain.OrganizationRead))

	organizationInvitations := handlers.NewOrganizationInvitationHandler(services.OrganizationInvitationService)
	e.POST("/organizations/:orgKey/invitations", v1(organizationInvitations.Create), SessionOnly, orgCan(domain.OrganizationMemberManage))
	e.GET("/organizations/:orgKey/invitations", v1(organizationInvitations.List), orgCan(domain.OrganizationMemberManage))
	e.DELETE("/organizations/:orgKey/invitations/:invitationId", v1(organizationInvitations.Delete), orgCan(domain.OrganizationMemberManage))
	e.POST("/accept-organization-invitation", v1(organizationInvitations.Accept))

	projects := handlers.NewProjectHandler(services.ProjectService)
	e.POST("/organizations/:orgKey/projects", v1(projects.Create), orgCan(domain.ProjectCreate))
	e.GET("/organizations/:orgKey/projects", v1(projects.ListInOrganization), orgCan(domain.OrganizationRead))
	e.GET("/projects", v1(projects.List))
	e.GET("/projects/:projectKey", v1(projects.Get), can(domain.ProjectRead))
	e.PUT("/projects/:projectKey", v1(projects.Update), can(domain.ProjectUpdate))
	e.DELETE("/projects/:projectKey", v1(projects.Delete), can(domain.ProjectDelete))

	access := handlers.NewAccessHandler(services.AuthorizationService)
	e.GET("/projects/access", v1(access.List))
	e.GET("/projects/:projectKey/access", v1(access.Get), can(domain.ProjectRead))
	e.GET("/actions", v1(access.ListActions))

	environments := handlers.NewEnvironmentHandler(services.EnvironmentService)
	e.POST("/projects/:projectKey/environments", v1(environments.Create), can(domain.EnvironmentCreate))
	e.GET("/projects/:projectKey/environments", v1(environments.List), can(domain.ProjectRead))
	e.PUT("/projects/:projectKey/environments/:environmentId", v1(environments.Update), can(domain.EnvironmentUpdate))
	e.DELETE("/projects/:projectKey/environments/:environmentId", v1(environments.Delete), can(domain.EnvironmentDelete))
	e.PUT("/projects/:projectKey/environment-protection", v1(environments.SetProtection), SessionOnly, can(domain.EnvironmentProtect))

	changeRequests := handlers.NewChangeRequestHandler(services.ChangeRequestService)
	e.GET("/projects/:projectKey/change-requests", v1(changeRequests.List), can(domain.ProjectRead))
	e.GET("/projects/:projectKey/change-requests/:changeRequestId", v1(changeRequests.Get), can(domain.ProjectRead))
	e.POST("/projects/:projectKey/change-requests/:changeRequestId/approve", v1(changeRequests.Approve), SessionOnly, can(domain.ProjectRead))
	e.POST("/projects/:projectKey/change-requests/:changeRequestId/close", v1(changeRequests.Close), SessionOnly, can(domain.ProjectRead))

	flags := handlers.NewFlagHandler(services.FlagService)
	e.POST("/projects/:projectKey/environments/:environmentId/flags", v1(flags.Create), can(domain.FlagCreate))
	e.GET("/projects/:projectKey/environments/:environmentId/flags", v1(flags.List), can(domain.EnvironmentRead))
	e.GET("/projects/:projectKey/environments/:environmentId/flag-tags", v1(flags.ListTags), can(domain.EnvironmentRead))
	e.POST("/projects/:projectKey/environments/:environmentId/flags/archive", v1(flags.Archive), can(domain.FlagUpdate))
	e.POST("/projects/:projectKey/environments/:environmentId/flags/unarchive", v1(flags.Unarchive), can(domain.FlagUpdate))
	e.GET("/projects/:projectKey/environments/:environmentId/flags/compare", v1(flags.Compare), can(domain.EnvironmentRead))
	e.POST("/projects/:projectKey/environments/:environmentId/flags/promote", v1(flags.Promote), can(domain.FlagUpdate))
	e.GET("/projects/:projectKey/environments/:environmentId/flags/:flagId", v1(flags.Get), can(domain.EnvironmentRead))
	e.POST("/projects/:projectKey/environments/:environmentId/flags/:flagId/test", v1(flags.Test), can(domain.EnvironmentRead))
	e.PUT("/projects/:projectKey/environments/:environmentId/flags/:flagId", v1(flags.Update), can(domain.FlagUpdate))
	e.GET("/projects/:projectKey/environments/:environmentId/flags/:flagId/versions", v1(flags.ListVersions), can(domain.EnvironmentRead))
	e.POST("/projects/:projectKey/environments/:environmentId/flags/:flagId/versions/:version/restore", v1(flags.RestoreVersion), can(domain.FlagUpdate))
	e.PATCH("/projects/:projectKey/environments/:environmentId/flags/:flagId", v1(flags.Patch), can(domain.FlagUpdate))
	e.DELETE("/projects/:projectKey/environments/:environmentId/flags/:flagId", v1(flags.Delete), can(domain.FlagDelete))

	sdk := handlers.NewSdkHandler(services.SdkService)
	e.POST("/projects/:projectKey/environments/:environmentId/sdk-tokens", v1(sdk.IssueTokens), can(domain.EnvironmentRead))
	e.GET("/projects/:projectKey/environments/:environmentId/sdk-state", v1(sdk.GetState), can(domain.EnvironmentRead))

	invitations := handlers.NewInvitationHandler(services.InvitationService)
	e.POST("/projects/:projectKey/invitations", v1(invitations.Create), SessionOnly, can(domain.MemberInvite))
	e.GET("/projects/:projectKey/invitations", v1(invitations.List), can(domain.MemberInvite))
	e.GET("/projects/:projectKey/invitations/roles", v1(invitations.ListRoles), can(domain.MemberInvite))
	e.DELETE("/projects/:projectKey/invitations/:invitationId", v1(invitations.Delete), can(domain.MemberInvite))
	e.POST("/accept-invitation", v1(invitations.Accept))

	members := handlers.NewMemberHandler(services.MemberService)
	e.GET("/projects/:projectKey/members", v1(members.List), can(domain.ProjectRead))
	e.PUT("/projects/:projectKey/members/:userId/roles", v1(members.SetRoles), SessionOnly, can(domain.MemberManage))
	e.PUT("/projects/:projectKey/members/:userId/policy", v1(members.SetPolicy), SessionOnly, can(domain.MemberManage))
	e.DELETE("/projects/:projectKey/members/:userId/policy", v1(members.RemovePolicy), SessionOnly, can(domain.MemberManage))
	e.DELETE("/projects/:projectKey/members/:userId", v1(members.Remove), can(domain.MemberRemove))
	e.DELETE("/projects/:projectKey/members/me", v1(members.Leave))

	policies := handlers.NewPolicyHandler(services.PolicyService)
	e.GET("/projects/:projectKey/policies", v1(policies.List), can(domain.ProjectRead))
	e.POST("/projects/:projectKey/policies", v1(policies.Create), can(domain.PolicyManage))
	e.PUT("/projects/:projectKey/policies/:policyId", v1(policies.Update), SessionOnly, can(domain.PolicyManage))
	e.DELETE("/projects/:projectKey/policies/:policyId", v1(policies.Delete), can(domain.PolicyManage))

	attributes := handlers.NewContextAttributeHandler(services.ContextAttributeService)
	e.GET("/projects/:projectKey/attributes", v1(attributes.List), can(domain.ProjectRead))
	e.POST("/projects/:projectKey/attributes", v1(attributes.Create), can(domain.AttributeManage))
	e.POST("/projects/:projectKey/attributes/import", v1(attributes.Import), can(domain.AttributeManage))
	e.POST("/projects/:projectKey/attributes/check", v1(attributes.Check), can(domain.ProjectRead))
	e.PUT("/projects/:projectKey/attributes/:attributeId", v1(attributes.Update), can(domain.AttributeManage))
	e.DELETE("/projects/:projectKey/attributes/:attributeId", v1(attributes.Delete), can(domain.AttributeManage))
	e.GET("/projects/:projectKey/attributes/:attributeId/flags", v1(attributes.ListFlags), can(domain.ProjectRead))
	e.GET("/projects/:projectKey/attributes/:attributeId/segments", v1(attributes.ListSegments), can(domain.ProjectRead))

	strategies := handlers.NewRolloutStrategyHandler(services.RolloutStrategyService)
	e.GET("/projects/:projectKey/rollout-strategies", v1(strategies.List), can(domain.ProjectRead))
	e.POST("/projects/:projectKey/rollout-strategies", v1(strategies.Create), can(domain.RolloutStrategyManage))
	e.PUT("/projects/:projectKey/rollout-strategies/:strategyId", v1(strategies.Update), can(domain.RolloutStrategyManage))
	e.DELETE("/projects/:projectKey/rollout-strategies/:strategyId", v1(strategies.Delete), can(domain.RolloutStrategyManage))

	segments := handlers.NewSegmentHandler(services.SegmentService)
	e.GET("/projects/:projectKey/segments", v1(segments.List), can(domain.ProjectRead))
	e.POST("/projects/:projectKey/segments", v1(segments.Create), can(domain.SegmentManage))
	e.PUT("/projects/:projectKey/segments/:segmentId", v1(segments.Update), can(domain.SegmentManage))
	e.DELETE("/projects/:projectKey/segments/:segmentId", v1(segments.Delete), can(domain.SegmentManage))
	e.GET("/projects/:projectKey/segments/:segmentId/flags", v1(segments.ListFlags), can(domain.ProjectRead))

	roles := handlers.NewRoleHandler(services.RoleService)
	e.GET("/projects/:projectKey/roles", v1(roles.List), can(domain.ProjectRead))
	e.POST("/projects/:projectKey/roles", v1(roles.Create), can(domain.RoleManage))
	e.PUT("/projects/:projectKey/roles/:roleId", v1(roles.Update), SessionOnly, can(domain.RoleManage))
	e.DELETE("/projects/:projectKey/roles/:roleId", v1(roles.Delete), can(domain.RoleManage))

	apiKeys := handlers.NewApiKeyHandler(services.ApiKeyService)
	e.POST("/projects/:projectKey/api-keys", v1(apiKeys.Create), SessionOnly, can(domain.ApiKeyCreate))
	e.GET("/projects/:projectKey/api-keys", v1(apiKeys.List), SessionOnly, can(domain.ApiKeyRead))
	e.DELETE("/projects/:projectKey/api-keys/:apiKeyId", v1(apiKeys.Delete), SessionOnly, can(domain.ApiKeyRevoke))

	audit := handlers.NewAuditHandler(services.AuditService)
	e.GET("/projects/:projectKey/audit-log", v1(audit.ListProject), can(domain.ProjectAuditLogRead))
	e.GET("/organizations/:orgKey/audit-log", v1(audit.ListOrganization), orgCan(domain.OrganizationAuditLogRead))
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
