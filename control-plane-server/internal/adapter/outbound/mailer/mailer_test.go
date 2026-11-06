package mailer

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"html"
	"io"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/textproto"
	"os"
	"strings"
	"testing"
	"time"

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

func TestSend(t *testing.T) {
	listener := listen(t)
	session := serveSmtp(listener)
	m := newSmtpMailer(t, listener.Addr().String())

	alice := userAddress(domain.User{Name: "Alice", Email: "alice@example.com"})
	if err := m.send(context.Background(), alice, passwordResetEmail, "http://localhost:3000/reset-password?token=abc"); err != nil {
		t.Fatalf("send: %v", err)
	}

	lines := <-session
	want := []string{
		"EHLO localhost",
		"AUTH PLAIN " + base64.StdEncoding.EncodeToString([]byte("\x00beacon\x00secret")),
		"MAIL FROM:<no-reply@beacon.dev>",
		"RCPT TO:<alice@example.com>",
		"DATA",
	}
	if len(lines) != len(want)+2 {
		t.Fatalf("session = %q, want %d commands, the message and QUIT", lines, len(want))
	}
	for i, line := range want {
		if lines[i] != line {
			t.Fatalf("command %d = %q, want %q", i, lines[i], line)
		}
	}
	if !strings.Contains(lines[len(want)], "Subject: "+passwordResetEmail.Subject) {
		t.Fatalf("message does not contain the subject:\n%s", lines[len(want)])
	}
	if last := lines[len(lines)-1]; last != "QUIT" {
		t.Fatalf("last command = %q, want QUIT", last)
	}
}

func TestSend_FinishesAfterCallerCancels(t *testing.T) {
	listener := listen(t)
	session := serveSmtp(listener)
	m := newSmtpMailer(t, listener.Addr().String())

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := m.send(ctx, &mail.Address{Address: "alice@example.com"}, passwordResetEmail, ""); err != nil {
		t.Fatalf("send with a canceled ctx: %v", err)
	}
	lines := <-session
	if len(lines) == 0 || lines[len(lines)-1] != "QUIT" {
		t.Fatalf("session = %q, want it to end with QUIT", lines)
	}
}

func TestSend_GivesUpAfterTimeout(t *testing.T) {
	m := newSmtpMailer(t, listen(t).Addr().String())
	m.timeout = 100 * time.Millisecond

	start := time.Now()
	err := m.send(context.Background(), &mail.Address{Address: "alice@example.com"}, passwordResetEmail, "")
	elapsed := time.Since(start)

	if !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("send error = %v, want a deadline exceeded error", err)
	}
	if elapsed > time.Second {
		t.Fatalf("send took %v against a silent server, want it to stop after its timeout", elapsed)
	}
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	t.Cleanup(func() { listener.Close() })
	return listener
}

func newSmtpMailer(t *testing.T, addr string) *Mailer {
	t.Helper()
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("SplitHostPort: %v", err)
	}
	m, err := New(Config{Host: host, Port: port, Username: "beacon", Password: "secret", From: "Beacon <no-reply@beacon.dev>"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return m
}

func serveSmtp(listener net.Listener) <-chan []string {
	session := make(chan []string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			session <- nil
			return
		}
		defer conn.Close()
		text := textproto.NewConn(conn)
		var lines []string
		defer func() { session <- lines }()
		text.PrintfLine("220 beacon.test ESMTP")
		for {
			line, err := text.ReadLine()
			if err != nil {
				return
			}
			lines = append(lines, line)
			switch {
			case strings.HasPrefix(line, "EHLO "):
				text.PrintfLine("250-beacon.test")
				text.PrintfLine("250 AUTH PLAIN")
			case strings.HasPrefix(line, "AUTH PLAIN "):
				text.PrintfLine("235 2.7.0 Authentication successful")
			case strings.HasPrefix(line, "MAIL FROM:"), strings.HasPrefix(line, "RCPT TO:"):
				text.PrintfLine("250 2.1.0 OK")
			case line == "DATA":
				text.PrintfLine("354 Go ahead")
				data, err := text.ReadDotBytes()
				if err != nil {
					return
				}
				lines = append(lines, string(data))
				text.PrintfLine("250 2.0.0 Queued")
			case line == "QUIT":
				text.PrintfLine("221 2.0.0 Bye")
				return
			default:
				text.PrintfLine("502 5.5.2 Unknown command")
			}
		}
	}()
	return session
}

func TestNew_InvalidFrom(t *testing.T) {
	if _, err := New(Config{From: "not an address"}); err == nil {
		t.Fatal("New accepted an invalid from address")
	}
}
