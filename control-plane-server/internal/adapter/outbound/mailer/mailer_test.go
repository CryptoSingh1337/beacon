package mailer

import (
	"bytes"
	"html"
	"io"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestMessage(t *testing.T) {
	m, err := New(Config{
		From:                "Beacon <no-reply@beacon.dev>",
		VerifyUrl:           "http://localhost:3000/verify-email",
		ResetPasswordUrl:    "http://localhost:3000/reset-password",
		ForgotPasswordUrl:   "http://localhost:3000/forgot-password",
		AcceptInvitationUrl: "http://localhost:3000/accept-invitation",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	alice := userAddress(domain.User{Name: "Alice", Email: "alice@example.com"})
	invitation := invitationEmail(domain.PendingInvitation{Project: "Checkout <beta>", Role: domain.EditorRole, InvitedBy: "Alice"})
	tests := []struct {
		name     string
		to       *mail.Address
		email    email
		link     string
		wantTo   string
		wantBody []string
	}{
		{"verification", alice, verificationEmail, tokenLink(m.cfg.VerifyUrl, "header.payload.signature"), `"Alice" <alice@example.com>`,
			[]string{"Hi Alice,", `href="http://localhost:3000/verify-email?token=header.payload.signature"`}},
		{"password reset", alice, passwordResetEmail, tokenLink(m.cfg.ResetPasswordUrl, "header.payload.signature"), `"Alice" <alice@example.com>`,
			[]string{"Hi Alice,", `href="http://localhost:3000/reset-password?token=header.payload.signature"`}},
		{"add password", alice, addPasswordEmail, tokenLink(m.cfg.ResetPasswordUrl, "header.payload.signature"), `"Alice" <alice@example.com>`,
			[]string{"Hi Alice,", `href="http://localhost:3000/reset-password?token=header.payload.signature"`}},
		{"totp enabled", alice, totpEnabledEmail, m.cfg.ForgotPasswordUrl, `"Alice" <alice@example.com>`,
			[]string{"Hi Alice,", `href="http://localhost:3000/forgot-password"`}},
		{"totp disabled", alice, totpDisabledEmail, m.cfg.ForgotPasswordUrl, `"Alice" <alice@example.com>`,
			[]string{"Hi Alice,", `href="http://localhost:3000/forgot-password"`}},
		{"password changed", alice, passwordChangedEmail, m.cfg.ForgotPasswordUrl, `"Alice" <alice@example.com>`,
			[]string{"Hi Alice,", `href="http://localhost:3000/forgot-password"`}},
		{"invitation", &mail.Address{Address: "bob@example.com"}, invitation, tokenLink(m.cfg.AcceptInvitationUrl, "abc"), "<bob@example.com>",
			[]string{"Hi,", "Alice invited you to join the Checkout &lt;beta&gt; project on Beacon with the EDITOR role.", `href="http://localhost:3000/accept-invitation?token=abc"`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := m.message(tt.to, tt.email, tt.link)
			if err != nil {
				t.Fatalf("message: %v", err)
			}

			msg, err := mail.ReadMessage(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("ReadMessage: %v", err)
			}
			headers := map[string]string{
				"From":         `"Beacon" <no-reply@beacon.dev>`,
				"To":           tt.wantTo,
				"Subject":      tt.email.Subject,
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
			for _, want := range append([]string{"<title>" + html.EscapeString(tt.email.Subject) + "</title>", tt.email.Action}, tt.wantBody...) {
				if !strings.Contains(string(body), want) {
					t.Fatalf("body does not contain %q:\n%s", want, body)
				}
			}
		})
	}
}

func TestMessage_WithoutLink(t *testing.T) {
	m, err := New(Config{From: "Beacon <no-reply@beacon.dev>"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	raw, err := m.message(userAddress(domain.User{Name: "Alice", Email: "alice@example.com"}), accountDeletedEmail, "")
	if err != nil {
		t.Fatalf("message: %v", err)
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("ReadMessage: %v", err)
	}
	if got := msg.Header.Get("Subject"); got != "Your Beacon account was deleted" {
		t.Fatalf("Subject = %q", got)
	}
	body, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
	if err != nil {
		t.Fatalf("decoding body: %v", err)
	}
	for _, want := range []string{"Hi Alice,", html.EscapeString(accountDeletedEmail.Intro), html.EscapeString(accountDeletedEmail.Footer)} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("body does not contain %q:\n%s", want, body)
		}
	}
	for _, unwanted := range []string{"<a href", "Or open this link"} {
		if strings.Contains(string(body), unwanted) {
			t.Fatalf("body contains %q, want no button or link:\n%s", unwanted, body)
		}
	}
}

func TestNew_InvalidFrom(t *testing.T) {
	if _, err := New(Config{From: "not an address"}); err == nil {
		t.Fatal("New accepted an invalid from address")
	}
}
