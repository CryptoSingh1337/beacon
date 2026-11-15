package application

import (
	"context"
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
	if command.HasPassword {
		if command.Password == "" {
			return domain.TotpSetup{}, fmt.Errorf("%w: password is required", domain.ErrInvalidInput)
		}
		if _, err := s.auth.ConfirmPassword(ctx, command.Email, command.Password, command.Ip); err != nil {
			return domain.TotpSetup{}, err
		}
	}
	setup, err := s.totp.StartSetup(ctx, command.UserId, command.Email)
	if err != nil {
		return domain.TotpSetup{}, err
	}
	slog.InfoContext(ctx, "Started TOTP setup")
	return setup, nil
}

func (s *TotpApplicationService) EnableTotp(ctx context.Context, command domain.EnableTotpCommand) ([]string, error) {
	totp, step, err := s.totp.VerifySetupCode(ctx, command.UserId, command.Code)
	if err != nil {
		return nil, err
	}
	var codes []string
	err = s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		codes, err = s.totp.Enable(ctx, totp, step)
		return err
	})
	if err != nil {
		return nil, err
	}
	slog.InfoContext(ctx, "Turned TOTP on")
	user := domain.User{Id: command.UserId, Name: command.Name, Email: command.Email}
	sendUserEmail(ctx, user, s.mailer.SendTotpEnabledEmail, "TOTP enabled")
	return codes, nil
}

func (s *TotpApplicationService) DisableTotp(ctx context.Context, command domain.DisableTotpCommand) error {
	recovery, err := s.totp.VerifyCode(ctx, command.UserId, command.Code)
	if err != nil {
		return err
	}
	err = s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.totp.Disable(ctx, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Turned TOTP off", "method", codeMethod(recovery))
	user := domain.User{Id: command.UserId, Name: command.Name, Email: command.Email}
	sendUserEmail(ctx, user, s.mailer.SendTotpDisabledEmail, "TOTP disabled")
	return nil
}

func codeMethod(recovery bool) string {
	if recovery {
		return "recovery_code"
	}
	return "totp"
}
