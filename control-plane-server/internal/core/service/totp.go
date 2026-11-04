package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const (
	totpCodeLength     = 6
	recoveryCodeCount  = 10
	recoveryCodeLength = 12
	maxCodeAttempts    = 5
	codeAttemptWindow  = 15 * time.Minute
)

var errIncorrectCode = fmt.Errorf("%w: code is incorrect", domain.ErrInvalidInput)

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

func (s *TotpDomainService) StartSetup(ctx context.Context, user domain.User) (domain.TotpSetup, error) {
	enabled, err := s.Enabled(ctx, user.Id)
	if err != nil {
		return domain.TotpSetup{}, err
	}
	if enabled {
		return domain.TotpSetup{}, domain.ErrTotpEnabled
	}
	setup, err := s.otp.Generate(user.Email)
	if err != nil {
		return domain.TotpSetup{}, err
	}
	_, err = s.totps.UpsertPending(ctx, domain.UserTotp{
		UserId:    user.Id,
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

func (s *TotpDomainService) Enable(ctx context.Context, userId uint64, code string) ([]string, error) {
	totp, err := s.totps.FindByUser(ctx, userId)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, fmt.Errorf("%w: no TOTP setup to confirm", domain.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	if totp.EnabledAt != nil {
		return nil, domain.ErrTotpEnabled
	}
	step, ok, err := s.validate(totp, normalizeCode(code))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errIncorrectCode
	}
	now := s.now()
	_, err = s.totps.Enable(ctx, totp.Id, totp.Secret, now, step)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, fmt.Errorf("%w: TOTP setup was restarted, scan the new code", domain.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	codes, hashes := newRecoveryCodes()
	if err := s.recoveryCodes.Replace(ctx, userId, hashes, now); err != nil {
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
	recovery := !isTotpCode(code)
	var ok bool
	if recovery {
		ok, err = s.useRecoveryCode(ctx, userId, code)
	} else {
		ok, err = s.useTotpCode(ctx, totp, code)
	}
	if err != nil {
		return false, err
	}
	if !ok {
		slog.InfoContext(ctx, "Code check failed: wrong code", "user_id", userId, "attempts", attempts, "recovery_code", recovery)
		return false, errIncorrectCode
	}
	if err := s.clearCodeAttempts(ctx, userId); err != nil {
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
	return step, ok && step > totp.LastUsedStep, nil
}

func (s *TotpDomainService) countCodeAttempt(ctx context.Context, userId uint64) (int, error) {
	now := s.now()
	metadata, err := s.metadata.Increment(ctx, userId, domain.FailedTotpAttempts, now, now.Add(-codeAttemptWindow))
	if err != nil {
		return 0, err
	}
	attempts, err := strconv.Atoi(metadata.Value)
	if err != nil {
		return 0, err
	}
	if attempts > maxCodeAttempts {
		slog.WarnContext(ctx, "Code check blocked: too many wrong codes", "user_id", userId, "attempts", attempts)
		return attempts, domain.ErrTooManyCodeAttempts
	}
	return attempts, nil
}

func (s *TotpDomainService) clearCodeAttempts(ctx context.Context, userId uint64) error {
	now := s.now()
	_, err := s.metadata.Upsert(ctx, domain.UserMetadata{
		UserId:    userId,
		Key:       domain.FailedTotpAttempts,
		Value:     "0",
		CreatedAt: now,
		UpdatedAt: &now,
	})
	return err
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
	return strings.NewReplacer(" ", "", "-", "").Replace(strings.ToLower(strings.TrimSpace(code)))
}

func isTotpCode(code string) bool {
	if len(code) != totpCodeLength {
		return false
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
