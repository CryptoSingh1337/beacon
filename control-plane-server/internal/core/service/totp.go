package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const (
	recoveryCodeCount  = 10
	recoveryCodeLength = 12
	maxCodeAttempts    = 5
	codeAttemptWindow  = 15 * time.Minute
	totpSetupLifetime  = 10 * time.Minute
)

var codeSeparators = strings.NewReplacer(" ", "", "-", "")

type TotpDomainService struct {
	totps         port.UserTotpRepository
	recoveryCodes port.UserRecoveryCodeRepository
	metadata      port.UserMetadataRepository
	otp           port.OtpGenerator
	cipher        port.SecretCipher
	now           func() time.Time
}

func NewTotpDomainService(totps port.UserTotpRepository, recoveryCodes port.UserRecoveryCodeRepository, metadata port.UserMetadataRepository, otp port.OtpGenerator, cipher port.SecretCipher) *TotpDomainService {
	return &TotpDomainService{
		totps:         totps,
		recoveryCodes: recoveryCodes,
		metadata:      metadata,
		otp:           otp,
		cipher:        cipher,
		now:           time.Now,
	}
}

func (s *TotpDomainService) Status(ctx context.Context, userId uint64) (domain.TotpStatus, error) {
	enabled, err := s.Enabled(ctx, userId)
	if err != nil || !enabled {
		return domain.TotpStatus{}, err
	}
	left, err := s.recoveryCodes.CountUnused(ctx, userId)
	if err != nil {
		return domain.TotpStatus{}, err
	}
	return domain.TotpStatus{Enabled: true, RecoveryCodesLeft: left}, nil
}

func (s *TotpDomainService) Enabled(ctx context.Context, userId uint64) (bool, error) {
	totp, err := s.totps.FindByUser(ctx, userId)
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return totp.EnabledAt != nil, nil
}

func (s *TotpDomainService) StartSetup(ctx context.Context, userId uint64, email string) (domain.TotpSetup, error) {
	setup, err := s.otp.Generate(email)
	if err != nil {
		return domain.TotpSetup{}, err
	}
	_, err = s.totps.UpsertPending(ctx, domain.UserTotp{
		UserId:    userId,
		Secret:    s.cipher.Seal(setup.Secret),
		CreatedAt: s.now(),
	})
	if errors.Is(err, domain.ErrNotFound) {
		return domain.TotpSetup{}, domain.ErrTotpEnabled
	}
	if err != nil {
		return domain.TotpSetup{}, err
	}
	return setup, nil
}

func (s *TotpDomainService) VerifySetupCode(ctx context.Context, userId uint64, code string) (domain.UserTotp, uint64, error) {
	totp, err := s.totps.FindByUser(ctx, userId)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.UserTotp{}, 0, fmt.Errorf("%w: no TOTP setup to confirm", domain.ErrNotFound)
	}
	if err != nil {
		return domain.UserTotp{}, 0, err
	}
	if totp.EnabledAt != nil {
		return domain.UserTotp{}, 0, domain.ErrTotpEnabled
	}
	if s.now().After(totp.CreatedAt.Add(totpSetupLifetime)) {
		return domain.UserTotp{}, 0, fmt.Errorf("%w: TOTP setup expired, start it again", domain.ErrNotFound)
	}
	attempts, err := s.countCodeAttempt(ctx, userId)
	if err != nil {
		return domain.UserTotp{}, 0, err
	}
	step, ok, err := s.validate(totp, normalizeCode(code))
	if err != nil {
		return domain.UserTotp{}, 0, err
	}
	if !ok {
		slog.InfoContext(ctx, "Code check failed: wrong code", "user_id", userId, "attempts", attempts)
		return domain.UserTotp{}, 0, fmt.Errorf("%w: code is incorrect", domain.ErrInvalidInput)
	}
	if err := resetAttempts(ctx, s.metadata, userId, domain.FailedTotpAttempts, s.now()); err != nil {
		return domain.UserTotp{}, 0, err
	}
	return totp, step, nil
}

func (s *TotpDomainService) Enable(ctx context.Context, totp domain.UserTotp, step uint64) ([]string, error) {
	now := s.now()
	_, err := s.totps.Enable(ctx, totp.Id, totp.Secret, now, step)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, fmt.Errorf("%w: TOTP setup was restarted, scan the new code", domain.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	codes, hashes := newRecoveryCodes()
	if err := s.recoveryCodes.Replace(ctx, totp.UserId, hashes, now); err != nil {
		return nil, err
	}
	return codes, nil
}

func (s *TotpDomainService) VerifyCode(ctx context.Context, userId uint64, code string) (bool, error) {
	totp, err := s.totps.FindByUser(ctx, userId)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && totp.EnabledAt == nil) {
		return false, domain.ErrTotpDisabled
	}
	if err != nil {
		return false, err
	}
	attempts, err := s.countCodeAttempt(ctx, userId)
	if err != nil {
		return false, err
	}
	code = normalizeCode(code)
	recovery := false
	ok, err := s.useTotpCode(ctx, totp, code)
	if err == nil && !ok {
		recovery, err = s.useRecoveryCode(ctx, userId, code)
		ok = recovery
	}
	if err != nil {
		return false, err
	}
	if !ok {
		slog.InfoContext(ctx, "Code check failed: wrong code", "user_id", userId, "attempts", attempts)
		return false, fmt.Errorf("%w: code is incorrect", domain.ErrInvalidInput)
	}
	if err := resetAttempts(ctx, s.metadata, userId, domain.FailedTotpAttempts, s.now()); err != nil {
		return false, err
	}
	return recovery, nil
}

func (s *TotpDomainService) Disable(ctx context.Context, userId uint64) error {
	if err := s.totps.Delete(ctx, userId); err != nil {
		return err
	}
	return s.recoveryCodes.DeleteByUser(ctx, userId)
}

func (s *TotpDomainService) useTotpCode(ctx context.Context, totp domain.UserTotp, code string) (bool, error) {
	step, ok, err := s.validate(totp, code)
	if err != nil || !ok {
		return false, err
	}
	_, err = s.totps.UseStep(ctx, totp.Id, step)
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (s *TotpDomainService) useRecoveryCode(ctx context.Context, userId uint64, code string) (bool, error) {
	err := s.recoveryCodes.Use(ctx, userId, hashToken(code), s.now())
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (s *TotpDomainService) validate(totp domain.UserTotp, code string) (uint64, bool, error) {
	secret, err := s.cipher.Open(totp.Secret)
	if err != nil {
		return 0, false, err
	}
	step, ok := s.otp.Validate(secret, code, s.now())
	return step, ok, nil
}

func (s *TotpDomainService) countCodeAttempt(ctx context.Context, userId uint64) (int, error) {
	now := s.now()
	attempts, err := incrementAttempts(ctx, s.metadata, userId, domain.FailedTotpAttempts, now, now.Add(-codeAttemptWindow), maxCodeAttempts)
	if errors.Is(err, domain.ErrNotFound) {
		slog.WarnContext(ctx, "Code check blocked: too many wrong codes", "user_id", userId)
		return 0, domain.ErrTooManyCodeAttempts
	}
	if err != nil {
		return 0, err
	}
	return attempts, nil
}

func newRecoveryCodes() ([]string, []string) {
	codes := make([]string, recoveryCodeCount)
	hashes := make([]string, recoveryCodeCount)
	for i := range codes {
		code := strings.ToLower(rand.Text()[:recoveryCodeLength])
		codes[i] = code[:4] + "-" + code[4:8] + "-" + code[8:]
		hashes[i] = hashToken(code)
	}
	return codes, hashes
}

func normalizeCode(code string) string {
	return codeSeparators.Replace(strings.ToLower(strings.TrimSpace(code)))
}
