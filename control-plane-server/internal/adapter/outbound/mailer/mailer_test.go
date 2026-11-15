package mailer

import (
	"context"
	"errors"
	"html"
	"net/mail"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type recordingSender struct {
	messages  []Message
	ctxErrs   []error
	deadlines []time.Time
	err       error
}

func (s *recordingSender) Send(ctx context.Context, msg Message) error {
	s.messages = append(s.messages, msg)
	s.ctxErrs = append(s.ctxErrs, ctx.Err())
	deadline, _ := ctx.Deadline()
	s.deadlines = append(s.deadlines, deadline)
	return s.err
}

func newMailer(t *testing.T, sender Sender) *Mailer {
	t.Helper()
	m, err := New(Config{
		From:                            "Beacon <no-reply@beacon.dev>",
		VerifyUrl:                       "http://localhost:3000/verify-email",
		ResetPasswordUrl:                "http://localhost:3000/reset-password",
		ForgotPasswordUrl:               "http://localhost:3000/forgot-password",
		AcceptInvitationUrl:             "http://localhost:3000/accept-invitation",
		AcceptOrganizationInvitationUrl: "http://localhost:3000/accept-organization-invitation",
	}, sender)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return m
}

func TestMessage(t *testing.T) {
	m := newMailer(t, &recordingSender{})

	alice := userAddress(domain.User{Name: "Alice", Email: "alice@example.com", EmailVerifiedAt: new(time.Now())})
	bob := &mail.Address{Address: "bob@example.com"}
	invitation := invitationEmail(domain.PendingInvitation{Project: "Checkout <beta>", Role: domain.EditorRole, InvitedBy: "Alice", InvitedByEmail: "alice@example.com"})
	organizationInvitation := organizationInvitationEmail(domain.PendingOrganizationInvitation{Organization: "Acme <beta>", Role: domain.ADMIN, InvitedBy: "Alice", InvitedByEmail: "alice@example.com"})
	tests := []struct {
		name     string
		to       *mail.Address
		email    email
		link     string
		wantBody []string
	}{
		{"verification", alice, verificationEmail, tokenLink(m.cfg.VerifyUrl, "header.payload.signature"),
			[]string{"Hi Alice,", `href="http://localhost:3000/verify-email?token=header.payload.signature"`}},
		{"password reset", alice, passwordResetEmail, tokenLink(m.cfg.ResetPasswordUrl, "header.payload.signature"),
			[]string{"Hi Alice,", `href="http://localhost:3000/reset-password?token=header.payload.signature"`}},
		{"add password", alice, addPasswordEmail, tokenLink(m.cfg.ResetPasswordUrl, "header.payload.signature"),
			[]string{"Hi Alice,", `href="http://localhost:3000/reset-password?token=header.payload.signature"`}},
		{"totp enabled", alice, totpEnabledEmail, m.cfg.ForgotPasswordUrl,
			[]string{"Hi Alice,", `href="http://localhost:3000/forgot-password"`}},
		{"totp disabled", alice, totpDisabledEmail, m.cfg.ForgotPasswordUrl,
			[]string{"Hi Alice,", `href="http://localhost:3000/forgot-password"`}},
		{"password changed", alice, passwordChangedEmail, m.cfg.ForgotPasswordUrl,
			[]string{"Hi Alice,", `href="http://localhost:3000/forgot-password"`}},
		{"invitation", bob, invitation, tokenLink(m.cfg.AcceptInvitationUrl, "abc"),
			[]string{"Hi,", "alice@example.com invited you to join a project on Beacon. Accept to see it.", `href="http://localhost:3000/accept-invitation?token=abc"`}},
		{"organization invitation", bob, organizationInvitation, tokenLink(m.cfg.AcceptOrganizationInvitationUrl, "abc"),
			[]string{"Hi,", "alice@example.com invited you to join an organization on Beacon with the ADMIN role. Accept to see it.", `href="http://localhost:3000/accept-organization-invitation?token=abc"`}},
		{"no name", bob, verificationEmail, tokenLink(m.cfg.VerifyUrl, "abc"),
			[]string{"Hi,", `href="http://localhost:3000/verify-email?token=abc"`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := m.message(tt.to, tt.email, tt.link)
			if err != nil {
				t.Fatalf("message: %v", err)
			}
			if got := msg.From.String(); got != `"Beacon" <no-reply@beacon.dev>` {
				t.Fatalf("From = %q, want the configured sender", got)
			}
			if msg.To != tt.to {
				t.Fatalf("To = %v, want %v", msg.To, tt.to)
			}
			if msg.Subject != tt.email.Subject {
				t.Fatalf("Subject = %q, want %q", msg.Subject, tt.email.Subject)
			}
			for _, want := range append([]string{"<title>" + html.EscapeString(tt.email.Subject) + "</title>", tt.email.Action}, tt.wantBody...) {
				if !strings.Contains(msg.Html, want) {
					t.Fatalf("body does not contain %q:\n%s", want, msg.Html)
				}
			}
		})
	}
}

func TestMessage_LeavesOutChosenNames(t *testing.T) {
	m := newMailer(t, &recordingSender{})
	lure := "Claim your refund at refunds-help.co"
	unverified := domain.User{Name: lure, Email: "victim@example.com"}
	tests := []struct {
		name  string
		to    *mail.Address
		email email
	}{
		{"verification to an unverified address", userAddress(unverified), verificationEmail},
		{"password reset to an unverified address", userAddress(unverified), passwordResetEmail},
		{"project invitation", &mail.Address{Address: "bob@example.com"}, invitationEmail(domain.PendingInvitation{
			Project: lure, Role: lure, InvitedBy: lure, InvitedByEmail: "alice@example.com",
		})},
		{"organization invitation", &mail.Address{Address: "bob@example.com"}, organizationInvitationEmail(domain.PendingOrganizationInvitation{
			Organization: lure, Role: domain.MEMBER, InvitedBy: lure, InvitedByEmail: "alice@example.com",
		})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := m.message(tt.to, tt.email, tokenLink(m.cfg.VerifyUrl, "abc"))
			if err != nil {
				t.Fatalf("message: %v", err)
			}
			if msg.To.Name != "" || strings.Contains(msg.Html, "refund") || !strings.Contains(msg.Html, "Hi,") {
				t.Fatalf("To = %v, body:\n%s\nwant no name in To and no chosen text in the body", msg.To, msg.Html)
			}
		})
	}
}

func TestMessage_WithoutLink(t *testing.T) {
	m := newMailer(t, &recordingSender{})
	msg, err := m.message(userAddress(domain.User{Name: "Alice", Email: "alice@example.com", EmailVerifiedAt: new(time.Now())}), accountDeletedEmail, "")
	if err != nil {
		t.Fatalf("message: %v", err)
	}
	if msg.Subject != "Your Beacon account was deleted" {
		t.Fatalf("Subject = %q", msg.Subject)
	}
	for _, want := range []string{"Hi Alice,", html.EscapeString(accountDeletedEmail.Intro), html.EscapeString(accountDeletedEmail.Footer)} {
		if !strings.Contains(msg.Html, want) {
			t.Fatalf("body does not contain %q:\n%s", want, msg.Html)
		}
	}
	for _, unwanted := range []string{"<a href", "Or open this link"} {
		if strings.Contains(msg.Html, unwanted) {
			t.Fatalf("body contains %q, want no button or link:\n%s", unwanted, msg.Html)
		}
	}
}

func TestSend_PassesTheMessageToTheSender(t *testing.T) {
	sender := &recordingSender{}
	m := newMailer(t, sender)

	if err := m.SendPasswordResetEmail(context.Background(), domain.User{Name: "Alice", Email: "alice@example.com", Password: new(string)}, "abc"); err != nil {
		t.Fatalf("SendPasswordResetEmail: %v", err)
	}

	if len(sender.messages) != 1 {
		t.Fatalf("sender got %d messages, want 1", len(sender.messages))
	}
	msg := sender.messages[0]
	if msg.To.Address != "alice@example.com" || msg.Subject != passwordResetEmail.Subject {
		t.Fatalf("message = %+v, want the password reset email to alice@example.com", msg)
	}
	if !strings.Contains(msg.Html, `href="http://localhost:3000/reset-password?token=abc"`) {
		t.Fatalf("body has no reset link:\n%s", msg.Html)
	}
}

func TestSend_ReturnsTheSenderError(t *testing.T) {
	failure := errors.New("send failed")
	m := newMailer(t, &recordingSender{err: failure})

	if err := m.SendAccountDeletedEmail(context.Background(), domain.User{Email: "alice@example.com"}); !errors.Is(err, failure) {
		t.Fatalf("SendAccountDeletedEmail error = %v, want the sender's error", err)
	}
}

func TestSend_OutlivesTheCallerWithinItsTimeout(t *testing.T) {
	sender := &recordingSender{}
	m := newMailer(t, sender)
	m.timeout = time.Minute

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	if err := m.send(ctx, &mail.Address{Address: "alice@example.com"}, passwordResetEmail, ""); err != nil {
		t.Fatalf("send with a canceled ctx: %v", err)
	}

	if err := sender.ctxErrs[0]; err != nil {
		t.Fatalf("sender ctx error = %v, want it alive after the caller canceled", err)
	}
	deadline := sender.deadlines[0]
	if deadline.IsZero() || deadline.After(start.Add(time.Minute+time.Second)) {
		t.Fatalf("sender ctx deadline = %v, want one within the mailer's timeout", deadline)
	}
}

func TestNew_InvalidFrom(t *testing.T) {
	if _, err := New(Config{From: "not an address"}, &recordingSender{}); err == nil {
		t.Fatal("New accepted an invalid from address")
	}
}
