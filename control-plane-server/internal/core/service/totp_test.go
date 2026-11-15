package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeTotps struct {
	rows   map[uint64]domain.UserTotp
	nextId uint64
}

func (f *fakeTotps) FindByUser(_ context.Context, userId uint64) (domain.UserTotp, error) {
	totp, ok := f.rows[userId]
	if !ok {
		return domain.UserTotp{}, domain.ErrNotFound
	}
	return totp, nil
}

func (f *fakeTotps) UpsertPending(_ context.Context, totp domain.UserTotp) (domain.UserTotp, error) {
	stored, ok := f.rows[totp.UserId]
	if ok && stored.EnabledAt != nil {
		return domain.UserTotp{}, domain.ErrNotFound
	}
	if !ok {
		f.nextId++
		stored = domain.UserTotp{Id: f.nextId, UserId: totp.UserId}
	}
	stored.Secret, stored.LastUsedStep, stored.CreatedAt = totp.Secret, 0, totp.CreatedAt
	f.rows[totp.UserId] = stored
	return stored, nil
}

func (f *fakeTotps) Enable(_ context.Context, id uint64, secret string, enabledAt time.Time, step uint64) (domain.UserTotp, error) {
	for userId, totp := range f.rows {
		if totp.Id == id && totp.Secret == secret && totp.EnabledAt == nil {
			totp.EnabledAt, totp.LastUsedStep = &enabledAt, step
			f.rows[userId] = totp
			return totp, nil
		}
	}
	return domain.UserTotp{}, domain.ErrNotFound
}

func (f *fakeTotps) UseStep(_ context.Context, id uint64, step uint64) (domain.UserTotp, error) {
	for userId, totp := range f.rows {
		if totp.Id == id && totp.EnabledAt != nil && totp.LastUsedStep < step {
			totp.LastUsedStep = step
			f.rows[userId] = totp
			return totp, nil
		}
	}
	return domain.UserTotp{}, domain.ErrNotFound
}

func (f *fakeTotps) Delete(_ context.Context, userId uint64) error {
	delete(f.rows, userId)
	return nil
}

type recoveryCode struct {
	hash string
	used bool
}

type fakeRecoveryCodes struct {
	codes map[uint64][]recoveryCode
}

func (f *fakeRecoveryCodes) Replace(_ context.Context, userId uint64, codeHashes []string, _ time.Time) error {
	f.codes[userId] = nil
	for _, hash := range codeHashes {
		f.codes[userId] = append(f.codes[userId], recoveryCode{hash: hash})
	}
	return nil
}

func (f *fakeRecoveryCodes) Use(_ context.Context, userId uint64, codeHash string, _ time.Time) error {
	for i, code := range f.codes[userId] {
		if code.hash == codeHash && !code.used {
			f.codes[userId][i].used = true
			return nil
		}
	}
	return domain.ErrNotFound
}

func (f *fakeRecoveryCodes) CountUnused(_ context.Context, userId uint64) (int, error) {
	count := 0
	for _, code := range f.codes[userId] {
		if !code.used {
			count++
		}
	}
	return count, nil
}

func (f *fakeRecoveryCodes) DeleteByUser(_ context.Context, userId uint64) error {
	delete(f.codes, userId)
	return nil
}

type fakeOtp struct {
	generated int
	steps     map[string]uint64
}

func (f *fakeOtp) Generate(accountName string) (domain.TotpSetup, error) {
	f.generated++
	secret := "SECRET" + strings.Repeat("A", f.generated)
	return domain.TotpSetup{Secret: secret, Uri: "otpauth://totp/Beacon:" + accountName, QrCode: "data:image/png;base64,"}, nil
}

func (f *fakeOtp) Validate(secret string, code string, _ time.Time) (uint64, bool) {
	if !strings.HasPrefix(secret, "SECRET") {
		return 0, false
	}
	step, ok := f.steps[code]
	return step, ok
}

type fakeCipher struct{}

func (fakeCipher) Seal(plaintext string) string {
	return "sealed:" + plaintext
}

func (fakeCipher) Open(sealed string) (string, error) {
	plaintext, ok := strings.CutPrefix(sealed, "sealed:")
	if !ok {
		return "", errors.New("not sealed")
	}
	return plaintext, nil
}

type totpFixture struct {
	svc           *TotpDomainService
	totps         *fakeTotps
	recoveryCodes *fakeRecoveryCodes
	metadata      *fakeMetadata
	at            time.Time
}

func newTotpFixture() *totpFixture {
	f := &totpFixture{
		totps:         &fakeTotps{rows: map[uint64]domain.UserTotp{}},
		recoveryCodes: &fakeRecoveryCodes{codes: map[uint64][]recoveryCode{}},
		metadata:      &fakeMetadata{rows: map[metadataKey]domain.UserMetadata{}},
		at:            now,
	}
	otp := &fakeOtp{steps: map[string]uint64{"100100": 100, "100101": 101, "100102": 102}}
	f.svc = NewTotpDomainService(f.totps, f.recoveryCodes, f.metadata, otp, fakeCipher{})
	f.svc.now = func() time.Time { return f.at }
	return f
}

func (f *totpFixture) enable(t *testing.T, userId uint64) []string {
	t.Helper()
	if _, err := f.svc.StartSetup(context.Background(), userId, "alice@example.com"); err != nil {
		t.Fatalf("StartSetup: %v", err)
	}
	codes, err := f.confirm(context.Background(), userId, "100100")
	if err != nil {
		t.Fatalf("Enable: %v", err)
	}
	return codes
}

func (f *totpFixture) confirm(ctx context.Context, userId uint64, code string) ([]string, error) {
	totp, step, err := f.svc.VerifySetupCode(ctx, userId, code)
	if err != nil {
		return nil, err
	}
	return f.svc.Enable(ctx, totp, step)
}

func (f *totpFixture) attempts(userId uint64) string {
	return f.metadata.rows[metadataKey{userId, domain.FailedTotpAttempts}].Value
}

func TestTotpStartSetup(t *testing.T) {
	ctx := context.Background()
	f := newTotpFixture()

	setup, err := f.svc.StartSetup(ctx, 1, "alice@example.com")
	if err != nil {
		t.Fatalf("StartSetup: %v", err)
	}
	if setup.Secret != "SECRETA" || setup.Uri != "otpauth://totp/Beacon:alice@example.com" {
		t.Fatalf("setup = %+v", setup)
	}
	if stored := f.totps.rows[1]; stored.Secret != "sealed:SECRETA" || stored.EnabledAt != nil {
		t.Fatalf("stored = %+v, want the sealed secret, pending", stored)
	}

	again, err := f.svc.StartSetup(ctx, 1, "alice@example.com")
	if err != nil || again.Secret != "SECRETAA" || f.totps.rows[1].Secret != "sealed:SECRETAA" {
		t.Fatalf("second StartSetup = %+v, %v, stored %+v, want the pending secret replaced", again, err, f.totps.rows[1])
	}

	if _, err := f.confirm(ctx, 1, "100100"); err != nil {
		t.Fatalf("Enable: %v", err)
	}
	if _, err := f.svc.StartSetup(ctx, 1, "alice@example.com"); !errors.Is(err, domain.ErrTotpEnabled) {
		t.Fatalf("StartSetup while on = %v, want %v", err, domain.ErrTotpEnabled)
	}
}

func TestTotpEnable(t *testing.T) {
	ctx := context.Background()
	f := newTotpFixture()

	if _, err := f.confirm(ctx, 1, "100100"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Enable without setup = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := f.svc.StartSetup(ctx, 1, "alice@example.com"); err != nil {
		t.Fatalf("StartSetup: %v", err)
	}
	if _, err := f.confirm(ctx, 1, "999999"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("Enable with a wrong code = %v, want %v", err, domain.ErrInvalidInput)
	}
	if f.totps.rows[1].EnabledAt != nil || f.attempts(1) != "1" {
		t.Fatalf("after a wrong code: totp %+v, attempts %q, want it pending with the code counted", f.totps.rows[1], f.attempts(1))
	}

	codes, err := f.confirm(ctx, 1, " 100 101 ")
	if err != nil {
		t.Fatalf("Enable: %v", err)
	}
	if stored := f.totps.rows[1]; stored.EnabledAt == nil || !stored.EnabledAt.Equal(now) || stored.LastUsedStep != 101 {
		t.Fatalf("stored = %+v, want enabled at %v with step 101", stored, now)
	}
	if f.attempts(1) != "0" {
		t.Fatalf("attempts = %q, want the right code to clear the count", f.attempts(1))
	}
	format := regexp.MustCompile(`^[a-z2-7]{4}-[a-z2-7]{4}-[a-z2-7]{4}$`)
	seen := map[string]bool{}
	for i, code := range codes {
		if !format.MatchString(code) || seen[code] {
			t.Fatalf("codes = %v, want %d distinct xxxx-xxxx-xxxx codes", codes, recoveryCodeCount)
		}
		seen[code] = true
		if f.recoveryCodes.codes[1][i].hash != hashToken(strings.ReplaceAll(code, "-", "")) {
			t.Fatalf("code %q is stored as %q, want its hash without hyphens", code, f.recoveryCodes.codes[1][i].hash)
		}
	}
	if len(codes) != recoveryCodeCount {
		t.Fatalf("got %d codes, want %d", len(codes), recoveryCodeCount)
	}

	if _, err := f.confirm(ctx, 1, "100102"); !errors.Is(err, domain.ErrTotpEnabled) {
		t.Fatalf("Enable while on = %v, want %v", err, domain.ErrTotpEnabled)
	}
}

func TestTotpEnable_TooManyAttempts(t *testing.T) {
	ctx := context.Background()
	f := newTotpFixture()
	if _, err := f.svc.StartSetup(ctx, 1, "alice@example.com"); err != nil {
		t.Fatalf("StartSetup: %v", err)
	}

	for i := range maxCodeAttempts {
		if _, err := f.confirm(ctx, 1, "999999"); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("wrong code %d = %v, want %v", i+1, err, domain.ErrInvalidInput)
		}
	}
	if _, err := f.confirm(ctx, 1, "100100"); !errors.Is(err, domain.ErrTooManyCodeAttempts) {
		t.Fatalf("right code after %d wrong ones = %v, want %v", maxCodeAttempts, err, domain.ErrTooManyCodeAttempts)
	}
	if f.totps.rows[1].EnabledAt != nil || len(f.recoveryCodes.codes[1]) != 0 {
		t.Fatalf("totp = %+v, want it still pending with no recovery codes", f.totps.rows[1])
	}

	f.at = now.Add(codeAttemptWindow + time.Second)
	if _, err := f.svc.StartSetup(ctx, 1, "alice@example.com"); err != nil {
		t.Fatalf("StartSetup: %v", err)
	}
	if _, err := f.confirm(ctx, 1, "100100"); err != nil {
		t.Fatalf("Enable after %v quiet = %v, want success", codeAttemptWindow, err)
	}
}

func TestTotpEnable_ExpiredSetup(t *testing.T) {
	ctx := context.Background()
	f := newTotpFixture()
	if _, err := f.svc.StartSetup(ctx, 1, "alice@example.com"); err != nil {
		t.Fatalf("StartSetup: %v", err)
	}

	f.at = now.Add(totpSetupLifetime + time.Second)
	_, err := f.confirm(ctx, 1, "100100")
	if !errors.Is(err, domain.ErrNotFound) || err.Error() != "not found: TOTP setup expired, start it again" {
		t.Fatalf("Enable after %v = %v, want the setup expired", totpSetupLifetime, err)
	}
	if f.totps.rows[1].EnabledAt != nil || f.attempts(1) != "" {
		t.Fatalf("totp %+v, attempts %q, want it pending and the code unchecked", f.totps.rows[1], f.attempts(1))
	}

	if _, err := f.svc.StartSetup(ctx, 1, "alice@example.com"); err != nil {
		t.Fatalf("StartSetup: %v", err)
	}
	f.at = f.at.Add(totpSetupLifetime)
	if _, err := f.confirm(ctx, 1, "100100"); err != nil {
		t.Fatalf("Enable %v into a new setup = %v, want success", totpSetupLifetime, err)
	}
}

func TestTotpVerifyCode(t *testing.T) {
	ctx := context.Background()
	f := newTotpFixture()
	codes := f.enable(t, 1)

	recovery, err := f.svc.VerifyCode(ctx, 1, "100101")
	if err != nil || recovery || f.totps.rows[1].LastUsedStep != 101 {
		t.Fatalf("VerifyCode = %v, %v, step %d, want a TOTP code at step 101", recovery, err, f.totps.rows[1].LastUsedStep)
	}
	for _, code := range []string{"100101", "100100"} {
		if _, err := f.svc.VerifyCode(ctx, 1, code); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("VerifyCode(%q) at or before the last step = %v, want %v", code, err, domain.ErrInvalidInput)
		}
	}

	typed := strings.ToUpper(strings.ReplaceAll(codes[3], "-", " "))
	recovery, err = f.svc.VerifyCode(ctx, 1, typed)
	if err != nil || !recovery {
		t.Fatalf("VerifyCode(%q) = %v, %v, want a recovery code", typed, recovery, err)
	}
	if _, err := f.svc.VerifyCode(ctx, 1, codes[3]); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("VerifyCode with a used recovery code = %v, want %v", err, domain.ErrInvalidInput)
	}
	if f.attempts(1) != "1" {
		t.Fatalf("attempts = %q, want 1 after the last wrong code", f.attempts(1))
	}
	if _, err := f.svc.VerifyCode(ctx, 1, "100102"); err != nil || f.attempts(1) != "0" {
		t.Fatalf("VerifyCode = %v, attempts %q, want success clearing the count", err, f.attempts(1))
	}

	if _, err := f.svc.VerifyCode(ctx, 2, "100102"); !errors.Is(err, domain.ErrTotpDisabled) || f.attempts(2) != "" {
		t.Fatalf("VerifyCode for a user without TOTP = %v, attempts %q, want %v and no count", err, f.attempts(2), domain.ErrTotpDisabled)
	}
}

func TestTotpVerifyCode_TooManyAttempts(t *testing.T) {
	ctx := context.Background()
	f := newTotpFixture()
	codes := f.enable(t, 1)

	for i := range maxCodeAttempts {
		if _, err := f.svc.VerifyCode(ctx, 1, "999999"); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("wrong code %d = %v, want %v", i+1, err, domain.ErrInvalidInput)
		}
	}
	if _, err := f.svc.VerifyCode(ctx, 1, codes[0]); !errors.Is(err, domain.ErrTooManyCodeAttempts) {
		t.Fatalf("right code after %d wrong ones = %v, want %v", maxCodeAttempts, err, domain.ErrTooManyCodeAttempts)
	}
	if left, _ := f.recoveryCodes.CountUnused(ctx, 1); left != recoveryCodeCount {
		t.Fatalf("recovery codes left = %d, want %d: a blocked attempt must not use one", left, recoveryCodeCount)
	}
	f.at = now.Add(10 * time.Minute)
	if _, err := f.svc.VerifyCode(ctx, 1, "999999"); !errors.Is(err, domain.ErrTooManyCodeAttempts) {
		t.Fatalf("wrong code while blocked = %v, want %v", err, domain.ErrTooManyCodeAttempts)
	}

	f.at = now.Add(codeAttemptWindow + time.Second)
	if _, err := f.svc.VerifyCode(ctx, 1, codes[0]); err != nil || f.attempts(1) != "0" {
		t.Fatalf("VerifyCode after %v quiet = %v, attempts %q, want success", codeAttemptWindow, err, f.attempts(1))
	}
}

func TestTotpStatus(t *testing.T) {
	ctx := context.Background()
	f := newTotpFixture()

	if status, err := f.svc.Status(ctx, 1); err != nil || status != (domain.TotpStatus{}) {
		t.Fatalf("Status without TOTP = %+v, %v, want off", status, err)
	}
	if _, err := f.svc.StartSetup(ctx, 1, "alice@example.com"); err != nil {
		t.Fatalf("StartSetup: %v", err)
	}
	if status, err := f.svc.Status(ctx, 1); err != nil || status != (domain.TotpStatus{}) {
		t.Fatalf("Status while pending = %+v, %v, want off", status, err)
	}
	codes, err := f.confirm(ctx, 1, "100100")
	if err != nil {
		t.Fatalf("Enable: %v", err)
	}
	if _, err := f.svc.VerifyCode(ctx, 1, codes[0]); err != nil {
		t.Fatalf("VerifyCode: %v", err)
	}
	if status, err := f.svc.Status(ctx, 1); err != nil || status != (domain.TotpStatus{Enabled: true, RecoveryCodesLeft: recoveryCodeCount - 1}) {
		t.Fatalf("Status = %+v, %v, want on with %d codes left", status, err, recoveryCodeCount-1)
	}
}

func TestTotpDisable(t *testing.T) {
	ctx := context.Background()
	f := newTotpFixture()
	f.enable(t, 1)

	if err := f.svc.Disable(ctx, 1); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	if enabled, err := f.svc.Enabled(ctx, 1); err != nil || enabled || len(f.recoveryCodes.codes[1]) != 0 {
		t.Fatalf("after Disable: enabled %v, %v, codes %v, want off with no codes", enabled, err, f.recoveryCodes.codes[1])
	}
}
