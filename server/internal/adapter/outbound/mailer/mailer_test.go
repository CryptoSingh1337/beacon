package mailer

import (
	"bytes"
	"io"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"

	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
)

func TestMessage(t *testing.T) {
	m, err := New(Config{
		From:             "Beacon <no-reply@beacon.dev>",
		VerifyUrl:        "http://localhost:3000/verify-email",
		ResetPasswordUrl: "http://localhost:3000/reset-password",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	tests := []struct {
		name         string
		subject      string
		templateName string
		pageUrl      string
		wantLink     string
	}{
		{"verification", verificationSubject, "verification.html", m.cfg.VerifyUrl, `href="http://localhost:3000/verify-email?token=header.payload.signature"`},
		{"password reset", passwordResetSubject, "password-reset.html", m.cfg.ResetPasswordUrl, `href="http://localhost:3000/reset-password?token=header.payload.signature"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := m.message(domain.User{Name: "Alice", Email: "alice@example.com"}, tt.subject, tt.templateName, tt.pageUrl, "header.payload.signature")
			if err != nil {
				t.Fatalf("message: %v", err)
			}

			msg, err := mail.ReadMessage(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("ReadMessage: %v", err)
			}
			headers := map[string]string{
				"From":         `"Beacon" <no-reply@beacon.dev>`,
				"To":           `"Alice" <alice@example.com>`,
				"Subject":      tt.subject,
				"Content-Type": "text/html; charset=UTF-8",
			}
			for name, want := range headers {
				if got := msg.Header.Get(name); got != want {
					t.Fatalf("%s = %q, want %q", name, got, want)
				}
			}

			body, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
			if err != nil {
				t.Fatalf("decoding body: %v", err)
			}
			for _, want := range []string{"Hi Alice,", tt.wantLink} {
				if !strings.Contains(string(body), want) {
					t.Fatalf("body does not contain %q:\n%s", want, body)
				}
			}
		})
	}
}

func TestNew_InvalidFrom(t *testing.T) {
	if _, err := New(Config{From: "not an address"}); err == nil {
		t.Fatal("New accepted an invalid from address")
	}
}
