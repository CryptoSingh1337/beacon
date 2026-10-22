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

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

//go:embed templates
var templates embed.FS

type email struct {
	Subject string
	Intro   string
	Action  string
	Footer  string
	Name    string
	Link    string
}

var (
	verificationEmail = email{
		Subject: "Verify your Beacon email",
		Intro:   "Confirm your email address to finish setting up your Beacon account.",
		Action:  "Verify email",
		Footer:  "If you didn't create a Beacon account, you can ignore this email.",
	}
	passwordResetEmail = email{
		Subject: "Reset your Beacon password",
		Intro:   "We received a request to reset the password of your Beacon account. Choose a new one to sign in again.",
		Action:  "Reset password",
		Footer:  "If you didn't ask to reset your password, you can ignore this email.",
	}
	passwordChangedEmail = email{
		Subject: "Your Beacon password was changed",
		Intro:   "The password of your Beacon account was just changed, and your other sessions were signed out. If you didn't do this, reset your password now.",
		Action:  "Reset password",
		Footer:  "If you changed it yourself, you can ignore this email.",
	}
	invitationEmail = email{
		Subject: "You're invited to a Beacon project",
		Intro:   "%s invited you to join the %s project on Beacon with the %s role.",
		Action:  "Accept invitation",
		Footer:  "If you weren't expecting this invitation, you can ignore this email.",
	}
)

type Config struct {
	Host                string
	Port                string
	Username            string
	Password            string
	From                string
	VerifyUrl           string
	ResetPasswordUrl    string
	ForgotPasswordUrl   string
	AcceptInvitationUrl string
}

type Mailer struct {
	cfg      Config
	from     *mail.Address
	template *template.Template
}

func New(cfg Config) (*Mailer, error) {
	from, err := mail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("invalid mail from address: %w", err)
	}
	parsed, err := template.ParseFS(templates, "templates/email.html")
	if err != nil {
		return nil, err
	}
	return &Mailer{cfg: cfg, from: from, template: parsed}, nil
}

func (m *Mailer) SendVerificationEmail(_ context.Context, user domain.User, token string) error {
	return m.send(user, verificationEmail, tokenLink(m.cfg.VerifyUrl, token))
}

func (m *Mailer) SendPasswordResetEmail(_ context.Context, user domain.User, token string) error {
	return m.send(user, passwordResetEmail, tokenLink(m.cfg.ResetPasswordUrl, token))
}

func (m *Mailer) SendPasswordChangedEmail(_ context.Context, user domain.User) error {
	return m.send(user, passwordChangedEmail, m.cfg.ForgotPasswordUrl)
}

func (m *Mailer) SendInvitationEmail(_ context.Context, invitation domain.PendingInvitation, token string) error {
	return m.send(domain.User{Email: invitation.Email}, invitedEmail(invitation), tokenLink(m.cfg.AcceptInvitationUrl, token))
}

func invitedEmail(invitation domain.PendingInvitation) email {
	e := invitationEmail
	e.Intro = fmt.Sprintf(e.Intro, invitation.InvitedBy, invitation.Project, invitation.Role)
	return e
}

func tokenLink(pageUrl string, token string) string {
	return pageUrl + "?token=" + url.QueryEscape(token)
}

func (m *Mailer) send(user domain.User, e email, link string) error {
	msg, err := m.message(user, e, link)
	if err != nil {
		return err
	}
	auth := smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
	return smtp.SendMail(net.JoinHostPort(m.cfg.Host, m.cfg.Port), auth, m.from.Address, []string{user.Email}, msg)
}

func (m *Mailer) message(user domain.User, e email, link string) ([]byte, error) {
	var msg bytes.Buffer
	fmt.Fprintf(&msg, "From: %s\r\n", m.from)
	fmt.Fprintf(&msg, "To: %s\r\n", &mail.Address{Name: user.Name, Address: user.Email})
	fmt.Fprintf(&msg, "Subject: %s\r\n", e.Subject)
	fmt.Fprintf(&msg, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	msg.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")

	body := quotedprintable.NewWriter(&msg)
	e.Name = user.Name
	e.Link = link
	if err := m.template.Execute(body, e); err != nil {
		return nil, err
	}
	if err := body.Close(); err != nil {
		return nil, err
	}
	return msg.Bytes(), nil
}
