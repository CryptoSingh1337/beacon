package rest

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"

	echojwt "github.com/labstack/echo-jwt/v5"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/inbound/mcp"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/inbound/rest/handlers"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/logging"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/util"
)

const (
	clientIpHeader    = "X-Beacon-Client-Ip"
	proxySecretHeader = "X-Beacon-Proxy-Secret"
	sessionKey        = "session"
)

func ClientIpExtractor(proxySecret string) echo.IPExtractor {
	fromForwardedFor := echo.ExtractIPFromXFFHeader()
	if proxySecret == "" {
		return fromForwardedFor
	}
	secret := []byte(proxySecret)
	return func(req *http.Request) string {
		if subtle.ConstantTimeCompare([]byte(req.Header.Get(proxySecretHeader)), secret) == 1 {
			if ip := net.ParseIP(req.Header.Get(clientIpHeader)); ip != nil {
				return ip.String()
			}
		}
		return fromForwardedFor(req)
	}
}

func LoggingMiddleware(logger *slog.Logger) echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod:   true,
		LogURI:      true,
		LogStatus:   true,
		LogLatency:  true,
		LogRemoteIP: true,
		HandleError: true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			level := slog.LevelInfo
			if v.Status >= http.StatusInternalServerError {
				level = slog.LevelError
			}
			attrs := []slog.Attr{
				slog.Group(logging.HttpKey,
					slog.String("method", v.Method),
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
					slog.Duration("latency", v.Latency),
				),
				slog.String("remote_ip", v.RemoteIP),
			}
			if panicErr, ok := errors.AsType[*middleware.PanicStackError](v.Error); ok {
				attrs = append(attrs, slog.String("error", panicErr.Err.Error()), slog.String(logging.StackKey, string(panicErr.Stack)))
			} else if v.Error != nil {
				attrs = append(attrs, slog.String("error", v.Error.Error()))
			}
			logger.LogAttrs(c.Request().Context(), level, "Request", attrs...)
			return nil
		},
	})
}

func RequestIDMiddleware() echo.MiddlewareFunc {
	return middleware.RequestIDWithConfig(middleware.RequestIDConfig{
		RequestIDHandler: func(c *echo.Context, requestId string) {
			withLogAttrs(c, "request_id", requestId)
		},
	})
}

func withLogAttrs(c *echo.Context, args ...any) {
	c.SetRequest(c.Request().WithContext(logging.With(c.Request().Context(), args...)))
}

func withMcp(c *echo.Context, id uint64, name string) {
	ctx := c.Request().Context()
	if mcp.InToolCall(ctx) {
		c.SetRequest(c.Request().WithContext(domain.WithMcp(ctx, domain.AuditMcp{Id: id, Name: name})))
	}
}

func NoStoreMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		return next(c)
	}
}

func BodyLimitMiddleware(limitBytes int64) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			req := c.Request()
			if req.ContentLength > limitBytes {
				return echo.ErrStatusRequestEntityTooLarge
			}
			req.Body = http.MaxBytesReader(c.Response(), req.Body, limitBytes)
			return next(c)
		}
	}
}

func RateLimitMiddleware(requestsPerMinute int) echo.MiddlewareFunc {
	return middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{
			Rate:  float64(requestsPerMinute) / 60,
			Burst: requestsPerMinute,
		}),
		IdentifierExtractor: func(c *echo.Context) (string, error) {
			return util.ClientNetwork(c.RealIP()), nil
		},
	})
}

func AuthMiddleware(auth port.AuthService, publicPaths []string, resourceMetadataUrl string) echo.MiddlewareFunc {
	return echojwt.WithConfig(echojwt.Config{
		Skipper: func(c *echo.Context) bool {
			return slices.Contains(publicPaths, c.Request().URL.Path)
		},
		ParseTokenFunc: func(c *echo.Context, token string) (any, error) {
			ctx := c.Request().Context()
			switch {
			case strings.HasPrefix(token, domain.OAuthAccessTokenPrefix):
				if c.Request().URL.Path != mcp.Path && !mcp.InToolCall(ctx) {
					return nil, fmt.Errorf("%w: OAuth tokens work only through /mcp", domain.ErrForbidden)
				}
				user, grant, err := auth.VerifyOAuthToken(ctx, domain.VerifyOAuthTokenQuery{Token: token})
				if err != nil {
					return nil, err
				}
				withMcp(c, grant.Id, grant.ClientName)
				withLogAttrs(c, "user_id", user.Id, "oauth_grant_id", grant.Id)
				return user, nil
			case strings.HasPrefix(token, domain.UserApiKeyPrefix):
				user, apiKey, err := auth.VerifyUserApiKey(ctx, domain.VerifyApiKeyQuery{Key: token})
				if err != nil {
					return nil, err
				}
				withMcp(c, apiKey.Id, apiKey.Name)
				withLogAttrs(c, "user_id", user.Id, "user_api_key_id", apiKey.Id)
				return user, nil
			case strings.HasPrefix(token, domain.ApiKeyPrefix):
				apiKey, err := auth.VerifyApiKey(ctx, domain.VerifyApiKeyQuery{Key: token})
				if err != nil {
					return nil, err
				}
				c.SetRequest(c.Request().WithContext(domain.WithApiKeyId(ctx, apiKey.Id)))
				withMcp(c, apiKey.Id, apiKey.Name)
				withLogAttrs(c, "api_key_id", apiKey.Id)
				return apiKey, nil
			}
			user, err := auth.VerifyAccessToken(ctx, domain.VerifyAccessTokenQuery{AccessToken: token})
			if err != nil {
				return nil, err
			}
			c.Set(sessionKey, true)
			withLogAttrs(c, "user_id", user.Id)
			return user, nil
		},
		ErrorHandler: func(c *echo.Context, err error) error {
			unauthenticated := errors.Is(err, echojwt.ErrJWTMissing) || errors.Is(err, domain.ErrInvalidToken)
			if unauthenticated && c.Request().URL.Path == mcp.Path {
				c.Response().Header().Set(echo.HeaderWWWAuthenticate, fmt.Sprintf(`Bearer resource_metadata="%s"`, resourceMetadataUrl))
			}
			if errors.Is(err, echojwt.ErrJWTMissing) {
				return echojwt.ErrJWTMissing
			}
			return err
		},
	})
}

func SessionOnly(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		if session, _ := c.Get(sessionKey).(bool); !session {
			return fmt.Errorf("%w: this route needs a signed-in session", domain.ErrForbidden)
		}
		return next(c)
	}
}

func RequirePermission(authz port.AuthorizationService, action string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			withLogAttrs(c, "action", action)
			projectKey, err := handlers.KeyParam(c, "projectKey")
			if err != nil {
				return err
			}
			environmentKey, err := handlers.KeyParam(c, "environmentKey")
			if err != nil {
				return err
			}
			query := domain.GetTargetQuery{ProjectKey: projectKey, EnvironmentKey: environmentKey}
			if apiKey, ok := handlers.ContextApiKey(c); ok {
				query.ApiKey = &apiKey
			} else {
				user, err := handlers.ContextUser(c)
				if err != nil {
					return err
				}
				query.UserId = user.Id
			}
			if c.Param("environmentId") != "" {
				environmentId, err := handlers.IdParam(c, "environmentId")
				if err != nil {
					return err
				}
				query.EnvironmentId = environmentId
			}

			target, err := authz.GetTarget(c.Request().Context(), query)
			if err != nil {
				return err
			}
			resource := domain.ProjectResource(target.Project.Key)
			if target.Environment != nil {
				c.Set("environment", *target.Environment)
				resource = domain.EnvironmentResource(target.Project.Key, target.Environment.Key)
			}
			withLogAttrs(c, "resource", resource)

			authorize := domain.AuthorizeQuery{Access: target.Access, Action: action, Resource: resource}
			if err := authz.Authorize(c.Request().Context(), authorize); err != nil {
				return err
			}
			c.Set("project", target.Project)
			c.Set("access", target.Access)
			return next(c)
		}
	}
}

func RequireOrganizationPermission(organizations port.OrganizationService, authz port.AuthorizationService, action string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			withLogAttrs(c, "action", action)
			user, err := handlers.ContextUser(c)
			if err != nil {
				return err
			}

			organizationKey, err := handlers.KeyParam(c, "orgKey")
			if err != nil {
				return err
			}
			query := domain.GetOrganizationQuery{OrganizationKey: organizationKey}
			organization, err := organizations.GetOrganization(c.Request().Context(), query)
			if err != nil {
				return err
			}

			authorize := domain.AuthorizeOrganizationQuery{UserId: user.Id, OrganizationId: organization.Id, Action: action}
			if err := authz.AuthorizeOrganization(c.Request().Context(), authorize); err != nil {
				return err
			}
			c.Set("organization", organization)
			return next(c)
		}
	}
}
