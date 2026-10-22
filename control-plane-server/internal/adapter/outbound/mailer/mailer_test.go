package mailer

import (
	"bytes"
	"io"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestMessage(t *testing.T) {
	m, err := New(Config{
		From:              "Beacon <no-reply@beacon.dev>",
		VerifyUrl:         "http://localhost:3000/verify-email",
		ResetPasswordUrl:  "http://localhost:3000/reset-password",
		ForgotPasswordUrl: "http://localhost:3000/forgot-password",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	tests := []struct {
		name     string
		email    email
		link     string
		wantLink string
	}{
		{"verification", verificationEmail, tokenLink(m.cfg.VerifyUrl, "header.payload.signature"), `href="http://localhost:3000/verify-email?token=header.payload.signature"`},
		{"password reset", passwordResetEmail, tokenLink(m.cfg.ResetPasswordUrl, "header.payload.signature"), `href="http://localhost:3000/reset-password?token=header.payload.signature"`},
		{"password changed", passwordChangedEmail, m.cfg.ForgotPasswordUrl, `href="http://localhost:3000/forgot-password"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := m.message(domain.User{Name: "Alice", Email: "alice@example.com"}, tt.email, tt.link)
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
			for _, want := range []string{"<title>" + tt.email.Subject + "</title>", "Hi Alice,", tt.email.Action, tt.wantLink} {
				if !strings.Contains(string(body), want) {
					t.Fatalf("body does not contain %q:\n%s", want, body)
				}
			}
		})
	}
}

func TestInvitationMessage(t *testing.T) {
	m, err := New(Config{From: "Beacon <no-reply@beacon.dev>", AcceptInvitationUrl: "http://localhost:3000/accept-invitation"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	invitation := domain.PendingInvitation{Email: "bob@example.com", Project: "Checkout <beta>", Role: domain.EditorRole, InvitedBy: "Alice"}
	raw, err := m.message(domain.User{Email: invitation.Email}, invitedEmail(invitation), tokenLink(m.cfg.AcceptInvitationUrl, "abc"))
	if err != nil {
		t.Fatalf("message: %v", err)
	}

	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("ReadMessage: %v", err)
	}
	if to := msg.Header.Get("To"); to != "<bob@example.com>" {
		t.Fatalf("To = %q, want %q", to, "<bob@example.com>")
	}
	body, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
	if err != nil {
		t.Fatalf("decoding body: %v", err)
	}
	for _, want := range []string{
		"Hi,",
		"Alice invited you to join the Checkout &lt;beta&gt; project on Beacon with the EDITOR role.",
		invitationEmail.Action,
		`href="http://localhost:3000/accept-invitation?token=abc"`,
	} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("body does not contain %q:\n%s", want, body)
		}
	}
}

func TestNew_InvalidFrom(t *testing.T) {
	if _, err := New(Config{From: "not an address"}); err == nil {
		t.Fatal("New accepted an invalid from address")
	}
}
