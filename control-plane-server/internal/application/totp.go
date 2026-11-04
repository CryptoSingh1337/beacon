package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type TotpApplicationService struct {
	auth       *service.AuthDomainService
	totp       *service.TotpDomainService
	transactor port.Transactor
	mailer     port.Mailer
}

func NewTotpApplicationService(auth *service.AuthDomainService, totp *service.TotpDomainService, transactor port.Transactor, mailer port.Mailer) *TotpApplicationService {
	return &TotpApplicationService{auth: auth, totp: totp, transactor: transactor, mailer: mailer}
}

func (s *TotpApplicationService) GetTotpStatus(ctx context.Context, query domain.GetTotpStatusQuery) (domain.TotpStatus, error) {
	return s.totp.Status(ctx, query.UserId)
}

func (s *TotpApplicationService) StartTotpSetup(ctx context.Context, command domain.StartTotpSetupCommand) (domain.TotpSetup, error) {
	user, err := s.auth.GetActiveUser(ctx, command.UserId)
	if err != nil {
		return domain.TotpSetup{}, err
	}
	if user.Password != nil {
		if command.Password == "" {
			return domain.TotpSetup{}, fmt.Errorf("%w: password is required", domain.ErrInvalidInput)
		}
		_, err := s.auth.Authenticate(ctx, user.Email, command.Password)
		if errors.Is(err, domain.ErrInvalidCredentials) {
			return domain.TotpSetup{}, fmt.Errorf("%w: current password is incorrect", domain.ErrInvalidInput)
		}
		if err != nil {
			return domain.TotpSetup{}, err
		}
	}
	setup, err := s.totp.StartSetup(ctx, user)
	if err != nil {
		return domain.TotpSetup{}, err
	}
	slog.InfoContext(ctx, "Started TOTP setup")
	return setup, nil
}

func (s *TotpApplicationService) EnableTotp(ctx context.Context, command domain.EnableTotpCommand) ([]string, error) {
	user, err := s.auth.GetActiveUser(ctx, command.UserId)
	if err != nil {
		return nil, err
	}
	var codes []string
	err = s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		codes, err = s.totp.Enable(ctx, user.Id, command.Code)
		return err
	})
	if err != nil {
		return nil, err
	}
	slog.InfoContext(ctx, "Turned TOTP on")
	s.sendTotpEmail(ctx, user, s.mailer.SendTotpEnabledEmail, "TOTP enabled")
	return codes, nil
}

func (s *TotpApplicationService) DisableTotp(ctx context.Context, command domain.DisableTotpCommand) error {
	user, err := s.auth.GetActiveUser(ctx, command.UserId)
	if err != nil {
		return err
	}
	recovery, err := s.totp.VerifyCode(ctx, user.Id, command.Code)
	if err != nil {
		return err
	}
	err = s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.totp.Disable(ctx, user.Id)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Turned TOTP off", "method", codeMethod(recovery))
	s.sendTotpEmail(ctx, user, s.mailer.SendTotpDisabledEmail, "TOTP disabled")
	return nil
}

func (s *TotpApplicationService) sendTotpEmail(ctx context.Context, user domain.User, send func(context.Context, domain.User) error, name string) {
	if err := send(ctx, user); err != nil {
		slog.ErrorContext(ctx, "Failed to send "+name+" email", "user_id", user.Id, "error", err)
		return
	}
	slog.InfoContext(ctx, "Sent "+name+" email", "user_id", user.Id)
}

func codeMethod(recovery bool) string {
	if recovery {
		return "recovery_code"
	}
	return "totp"
}
