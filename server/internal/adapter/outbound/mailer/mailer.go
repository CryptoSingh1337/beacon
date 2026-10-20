package mailer

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"html/template"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/url"
	"time"

	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
)

const verificationSubject = "Verify your Beacon email"

//go:embed templates
var templates embed.FS

type Config struct {
	Host      string
	Port      string
	Username  string
	Password  string
	From      string
	VerifyUrl string
}

type Mailer struct {
	cfg          Config
	from         *mail.Address
	verification *template.Template
}

func New(cfg Config) (*Mailer, error) {
	from, err := mail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("invalid mail from address: %w", err)
	}
	verification, err := template.ParseFS(templates, "templates/verification.html")
	if err != nil {
		return nil, err
	}
	return &Mailer{cfg: cfg, from: from, verification: verification}, nil
}

func (m *Mailer) SendVerificationEmail(_ context.Context, user domain.User, token string) error {
	msg, err := m.verificationMessage(user, token)
	if err != nil {
		return err
	}
	auth := smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
	return smtp.SendMail(net.JoinHostPort(m.cfg.Host, m.cfg.Port), auth, m.from.Address, []string{user.Email}, msg)
}

func (m *Mailer) verificationMessage(user domain.User, token string) ([]byte, error) {
	var msg bytes.Buffer
	fmt.Fprintf(&msg, "From: %s\r\n", m.from)
	fmt.Fprintf(&msg, "To: %s\r\n", &mail.Address{Name: user.Name, Address: user.Email})
	fmt.Fprintf(&msg, "Subject: %s\r\n", verificationSubject)
	fmt.Fprintf(&msg, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	msg.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")

	body := quotedprintable.NewWriter(&msg)
	link := m.cfg.VerifyUrl + "?token=" + url.QueryEscape(token)
	if err := m.verification.Execute(body, map[string]string{"Name": user.Name, "Link": link}); err != nil {
		return nil, err
	}
	if err := body.Close(); err != nil {
		return nil, err
	}
	return msg.Bytes(), nil
}
