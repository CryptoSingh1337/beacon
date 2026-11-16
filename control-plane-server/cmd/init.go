package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/distributionplane"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/evaluationengine"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/googleidentity"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/mailer"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/otpgenerator"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/passwordhasher"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/postgres"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/resendsender"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/secretcipher"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/smtpsender"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/tokenissuer"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/application"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/config"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/logging"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/util"
	distributionlib "github.com/CryptoSingh1337/beacon/distribution-plane"
	evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
	"github.com/CryptoSingh1337/beacon/shared/executor"
)

type App struct {
	Config *config.Config
	Server *echo.Echo
	Logger *slog.Logger
	Pool   *pgxpool.Pool
	Tasks  *executor.Executor
}

func NewApp() *App {
	app := &App{}
	app.Config = config.Load()
	app.Logger = logging.NewLogger(app.Config.Api.DebugMode, app.Config.Api.LogFile)
	ctx := context.Background()
	dbCfg := app.Config.Database
	app.Pool = util.MustFatalWithReturn(postgres.NewPool(ctx, postgres.PoolConfig{
		Url:                             dbCfg.Url,
		MaxConns:                        dbCfg.MaxConns,
		MinConns:                        dbCfg.MinConns,
		MaxConnLifetime:                 time.Duration(dbCfg.MaxConnLifetime) * time.Second,
		MaxConnIdleTime:                 time.Duration(dbCfg.MaxConnIdleTime) * time.Second,
		HealthCheckPeriod:               time.Duration(dbCfg.HealthCheckPeriod) * time.Second,
		LockTimeout:                     time.Duration(dbCfg.LockTimeout) * time.Millisecond,
		StatementTimeout:                time.Duration(dbCfg.StatementTimeout) * time.Millisecond,
		IdleInTransactionSessionTimeout: time.Duration(dbCfg.IdleInTransactionSessionTimeout) * time.Millisecond,
		TransactionTimeout:              time.Duration(dbCfg.TransactionTimeout) * time.Millisecond,
	}))
	poolCfg := app.Pool.Config()
	app.Logger.Info("Connected to database", "host", poolCfg.ConnConfig.Host, "port", poolCfg.ConnConfig.Port,
		"database", poolCfg.ConnConfig.Database, "max_conns", poolCfg.MaxConns)
	if app.Config.Api.OAuth.Google.ClientId == "" {
		app.Logger.Warn("Google sign-in is disabled: api.oauth.google.client_id is empty")
	}
	if app.Config.Api.Proxy.Secret == "" {
		app.Logger.Warn("Rate limits count requests from the web app as one client: api.proxy.secret is empty")
	}
	jwtCfg := app.Config.Api.Jwt
	tokens := tokenissuer.New(tokenissuer.Config{
		Issuer:               jwtCfg.Issuer,
		Audience:             jwtCfg.Audience,
		AccessSecrets:        jwtCfg.AccessToken.Secrets,
		AccessTTL:            time.Duration(jwtCfg.AccessToken.Exp) * time.Second,
		RefreshSecrets:       jwtCfg.RefreshToken.Secrets,
		RefreshTTL:           time.Duration(jwtCfg.RefreshToken.Exp) * time.Second,
		VerificationSecrets:  jwtCfg.EmailVerification.Secrets,
		VerificationTTL:      time.Duration(jwtCfg.EmailVerification.Exp) * time.Second,
		PasswordResetSecrets: jwtCfg.PasswordReset.Secrets,
		PasswordResetTTL:     time.Duration(jwtCfg.PasswordReset.Exp) * time.Second,
		MfaSecrets:           jwtCfg.Mfa.Secrets,
		MfaTTL:               time.Duration(jwtCfg.Mfa.Exp) * time.Second,
	})
	totpSecrets := util.MustFatalWithReturn(secretcipher.New(app.Config.Api.Totp.EncryptionKey))
	mailCfg := app.Config.Mail
	var sender mailer.Sender
	switch mailCfg.Provider {
	case config.MailProviderResend:
		if mailCfg.Resend.ApiKey == "" {
			app.Logger.Warn("Every email will fail: mail.resend.api_key is empty")
		}
		sender = resendsender.New(mailCfg.Resend.ApiKey)
	case config.MailProviderSmtp:
		sender = smtpsender.New(smtpsender.Config{
			Host:     mailCfg.Smtp.Host,
			Port:     mailCfg.Smtp.Port,
			Username: mailCfg.Smtp.Username,
			Password: mailCfg.Smtp.Password,
		})
	}
	mails := util.MustFatalWithReturn(mailer.New(mailer.Config{
		From:                            mailCfg.From,
		VerifyUrl:                       mailCfg.VerifyUrl,
		ResetPasswordUrl:                mailCfg.ResetPasswordUrl,
		ForgotPasswordUrl:               mailCfg.ForgotPasswordUrl,
		AcceptInvitationUrl:             mailCfg.AcceptInvitationUrl,
		AcceptOrganizationInvitationUrl: mailCfg.AcceptOrganizationInvitationUrl,
	}, sender))
	distributionCfg := app.Config.Distribution
	var distribution port.DistributionPlane = distributionplane.Disabled{}
	if distributionCfg.Enabled {
		distribution = util.MustFatalWithReturn(distributionplane.New(distributionlib.Config{
			ApiUrl:      distributionCfg.ApiUrl,
			ApiKey:      distributionCfg.ApiKey,
			TokenSecret: distributionCfg.TokenSecret,
			TokenTTL:    time.Duration(distributionCfg.TokenExp) * time.Second,
		}))
	} else {
		app.Logger.Warn("Flag distribution is disabled: distribution.enabled is false")
	}
	app.Tasks = util.MustFatalWithReturn(executor.New(executor.Config{
		NoOfWorkers: 4,
		QueueSize:   64,
		TaskTimeout: 30 * time.Second,
	}))
	repositories := postgres.New(app.Pool)
	domainServices := service.New(service.Dependencies{
		Repositories:     repositories,
		EvaluationEngine: evaluationengine.New(evalengine.New(app.Config.Engine.MaxCompiledRules)),
		PasswordHasher:   passwordhasher.New(),
		OtpGenerator:     otpgenerator.New(),
		SecretCipher:     totpSecrets,
	})
	applicationServices := application.New(application.Dependencies{
		DomainServices:   domainServices,
		Database:         app.Pool,
		Transactor:       postgres.NewTransactor(app.Pool),
		TokenIssuer:      tokens,
		IdentityVerifier: googleidentity.New(ctx, app.Config.Api.OAuth.Google.ClientId),
		Mailer:           mails,
		Tasks:            app.Tasks,
		Distribution:     distribution,
	})
	app.Server = NewServer(app.Config, applicationServices, app.Logger)
	return app
}

func (app *App) Run(ctx context.Context) error {
	defer app.Pool.Close()
	addr := net.JoinHostPort(app.Config.Api.Server.Addr, app.Config.Api.Server.Port)
	app.Logger.Info("Starting server", "addr", addr, "debug_mode", app.Config.Api.DebugMode, "log_file", app.Config.Api.LogFile)
	sc := echo.StartConfig{
		Address:         addr,
		HideBanner:      true,
		HidePort:        true,
		GracefulTimeout: 60 * time.Second,
		BeforeServeFunc: func(server *http.Server) error {
			server.WriteTimeout = 60 * time.Second
			return nil
		},
	}
	err := sc.Start(ctx, app.Server)
	tasksCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if tasksErr := app.Tasks.Shutdown(tasksCtx); tasksErr != nil {
		app.Logger.Warn("Background tasks didn't finish before shutdown", "error", tasksErr)
	}
	return err
}
