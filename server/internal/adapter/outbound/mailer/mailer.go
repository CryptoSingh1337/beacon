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

const (
	verificationSubject  = "Verify your Beacon email"
	passwordResetSubject = "Reset your Beacon password"
)

//go:embed templates
var templates embed.FS

type Config struct {
	Host             string
	Port             string
	Username         string
	Password         string
	From             string
	VerifyUrl        string
	ResetPasswordUrl string
}

type Mailer struct {
	cfg       Config
	from      *mail.Address
	templates *template.Template
}

func New(cfg Config) (*Mailer, error) {
	from, err := mail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("invalid mail from address: %w", err)
	}
	parsed, err := template.ParseFS(templates, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Mailer{cfg: cfg, from: from, templates: parsed}, nil
}

func (m *Mailer) SendVerificationEmail(_ context.Context, user domain.User, token string) error {
	return m.send(user, verificationSubject, "verification.html", m.cfg.VerifyUrl, token)
}

func (m *Mailer) SendPasswordResetEmail(_ context.Context, user domain.User, token string) error {
	return m.send(user, passwordResetSubject, "password-reset.html", m.cfg.ResetPasswordUrl, token)
}

func (m *Mailer) send(user domain.User, subject string, templateName string, pageUrl string, token string) error {
	msg, err := m.message(user, subject, templateName, pageUrl, token)
	if err != nil {
		return err
	}
	auth := smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
	return smtp.SendMail(net.JoinHostPort(m.cfg.Host, m.cfg.Port), auth, m.from.Address, []string{user.Email}, msg)
}

func (m *Mailer) message(user domain.User, subject string, templateName string, pageUrl string, token string) ([]byte, error) {
	var msg bytes.Buffer
	fmt.Fprintf(&msg, "From: %s\r\n", m.from)
	fmt.Fprintf(&msg, "To: %s\r\n", &mail.Address{Name: user.Name, Address: user.Email})
	fmt.Fprintf(&msg, "Subject: %s\r\n", subject)
	fmt.Fprintf(&msg, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	msg.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")

	body := quotedprintable.NewWriter(&msg)
	link := pageUrl + "?token=" + url.QueryEscape(token)
	if err := m.templates.ExecuteTemplate(body, templateName, map[string]string{"Name": user.Name, "Link": link}); err != nil {
		return nil, err
	}
	if err := body.Close(); err != nil {
		return nil, err
	}
	return msg.Bytes(), nil
}
