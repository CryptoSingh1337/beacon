package smtpsender

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/textproto"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/mailer"
)

const subject = "Reset your Beacon password"

func testMessage(to *mail.Address) mailer.Message {
	return mailer.Message{
		From:    &mail.Address{Name: "Beacon", Address: "no-reply@beacon.dev"},
		To:      to,
		Subject: subject,
		Html:    `<p>Hi Alice,</p><a href="http://localhost:3000/reset-password?token=abc">Reset password</a>` + strings.Repeat("x", 100),
	}
}

func TestMessage(t *testing.T) {
	tests := []struct {
		name   string
		to     *mail.Address
		wantTo string
	}{
		{"with name", &mail.Address{Name: "Alice", Address: "alice@example.com"}, `"Alice" <alice@example.com>`},
		{"no name", &mail.Address{Address: "bob@example.com"}, "<bob@example.com>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sent := testMessage(tt.to)
			raw, err := message(sent)
			if err != nil {
				t.Fatalf("message: %v", err)
			}

			msg, err := mail.ReadMessage(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("ReadMessage: %v", err)
			}
			headers := map[string]string{
				"From":                      `"Beacon" <no-reply@beacon.dev>`,
				"To":                        tt.wantTo,
				"Subject":                   subject,
				"Content-Type":              "text/html; charset=UTF-8",
				"Content-Transfer-Encoding": "quoted-printable",
			}
			for name, want := range headers {
				if got := msg.Header.Get(name); got != want {
					t.Fatalf("%s = %q, want %q", name, got, want)
				}
			}
			if _, err := msg.Header.Date(); err != nil {
				t.Fatalf("Date: %v", err)
			}

			body, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
			if err != nil {
				t.Fatalf("decoding body: %v", err)
			}
			if string(body) != sent.Html {
				t.Fatalf("body = %q, want %q", body, sent.Html)
			}
		})
	}
}

func TestSend(t *testing.T) {
	listener := listen(t)
	session := serveSmtp(listener, true)
	s := newSender(t, listener.Addr().String(), "beacon")

	if err := s.Send(context.Background(), testMessage(&mail.Address{Name: "Alice", Address: "alice@example.com"})); err != nil {
		t.Fatalf("Send: %v", err)
	}

	checkSession(t, <-session, []string{
		"EHLO localhost",
		"AUTH PLAIN " + base64.StdEncoding.EncodeToString([]byte("\x00beacon\x00secret")),
		"MAIL FROM:<no-reply@beacon.dev>",
		"RCPT TO:<alice@example.com>",
		"DATA",
	})
}

func TestSend_WithoutUsernameSkipsAuth(t *testing.T) {
	listener := listen(t)
	session := serveSmtp(listener, false)
	s := newSender(t, listener.Addr().String(), "")

	if err := s.Send(context.Background(), testMessage(&mail.Address{Address: "alice@example.com"})); err != nil {
		t.Fatalf("Send to a server without AUTH: %v", err)
	}

	checkSession(t, <-session, []string{
		"EHLO localhost",
		"MAIL FROM:<no-reply@beacon.dev>",
		"RCPT TO:<alice@example.com>",
		"DATA",
	})
}

func TestSend_UsernameNeedsAuth(t *testing.T) {
	listener := listen(t)
	serveSmtp(listener, false)
	s := newSender(t, listener.Addr().String(), "beacon")

	err := s.Send(context.Background(), testMessage(&mail.Address{Address: "alice@example.com"}))
	if err == nil || !strings.Contains(err.Error(), "doesn't support AUTH") {
		t.Fatalf("Send error = %v, want one saying the server doesn't support AUTH", err)
	}
}

func TestSend_GivesUpAtTheDeadline(t *testing.T) {
	s := newSender(t, listen(t).Addr().String(), "beacon")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := s.Send(ctx, testMessage(&mail.Address{Address: "alice@example.com"}))
	elapsed := time.Since(start)

	if !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("Send error = %v, want a deadline exceeded error", err)
	}
	if elapsed > time.Second {
		t.Fatalf("Send took %v against a silent server, want it to stop at the deadline", elapsed)
	}
}

func checkSession(t *testing.T, lines []string, want []string) {
	t.Helper()
	if len(lines) != len(want)+2 {
		t.Fatalf("session = %q, want %d commands, the message and QUIT", lines, len(want))
	}
	for i, line := range want {
		if lines[i] != line {
			t.Fatalf("command %d = %q, want %q", i, lines[i], line)
		}
	}
	if !strings.Contains(lines[len(want)], "Subject: "+subject) {
		t.Fatalf("message does not contain the subject:\n%s", lines[len(want)])
	}
	if last := lines[len(lines)-1]; last != "QUIT" {
		t.Fatalf("last command = %q, want QUIT", last)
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

func newSender(t *testing.T, addr string, username string) *Sender {
	t.Helper()
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("SplitHostPort: %v", err)
	}
	return New(Config{Host: host, Port: port, Username: username, Password: "secret"})
}

func serveSmtp(listener net.Listener, auth bool) <-chan []string {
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
			case strings.HasPrefix(line, "EHLO ") && auth:
				text.PrintfLine("250-beacon.test")
				text.PrintfLine("250 AUTH PLAIN")
			case strings.HasPrefix(line, "EHLO "):
				text.PrintfLine("250 beacon.test")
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
