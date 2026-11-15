package mailer

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

//go:embed templates
var templates embed.FS

const sendTimeout = 10 * time.Second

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
	addPasswordEmail = email{
		Subject: "Add a password to your Beacon account",
		Intro:   "We received a request to add a password to your Beacon account, which signs in with Google. Choose one to also sign in with your email and password.",
		Action:  "Add password",
		Footer:  "If you didn't ask to add a password, you can ignore this email.",
	}
	passwordChangedEmail = email{
		Subject: "Your Beacon password was changed",
		Intro:   "The password of your Beacon account was just changed, and your other sessions were signed out. If you didn't do this, reset your password now.",
		Action:  "Reset password",
		Footer:  "If you changed it yourself, you can ignore this email.",
	}
	totpEnabledEmail = email{
		Subject: "Two-factor authentication is on for your Beacon account",
		Intro:   "Signing in to your Beacon account now asks for a code from an authenticator app. If you didn't turn this on, reset your password now.",
		Action:  "Reset password",
		Footer:  "If you turned it on yourself, you can ignore this email.",
	}
	totpDisabledEmail = email{
		Subject: "Two-factor authentication is off for your Beacon account",
		Intro:   "Signing in to your Beacon account no longer asks for a code from an authenticator app. If you didn't turn this off, reset your password now and turn it back on.",
		Action:  "Reset password",
		Footer:  "If you turned it off yourself, you can ignore this email.",
	}
	accountDeletedEmail = email{
		Subject: "Your Beacon account was deleted",
		Intro:   "Your Beacon account was deleted, along with the organizations you were the only owner of. Every session was signed out and your personal API keys were revoked.",
		Footer:  "You can sign up again with this email at any time. If you didn't delete your account, someone else had access to it.",
	}
)

type Message struct {
	From    *mail.Address
	To      *mail.Address
	Subject string
	Html    string
}

type Sender interface {
	Send(ctx context.Context, msg Message) error
}

type Config struct {
	From                            string
	VerifyUrl                       string
	ResetPasswordUrl                string
	ForgotPasswordUrl               string
	AcceptInvitationUrl             string
	AcceptOrganizationInvitationUrl string
}

type Mailer struct {
	cfg      Config
	from     *mail.Address
	template *template.Template
	sender   Sender
	timeout  time.Duration
}

func New(cfg Config, sender Sender) (*Mailer, error) {
	from, err := mail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("invalid mail from address: %w", err)
	}
	parsed, err := template.ParseFS(templates, "templates/email.html")
	if err != nil {
		return nil, err
	}
	return &Mailer{cfg: cfg, from: from, template: parsed, sender: sender, timeout: sendTimeout}, nil
}

func (m *Mailer) SendVerificationEmail(ctx context.Context, user domain.User, token string) error {
	return m.send(ctx, userAddress(user), verificationEmail, tokenLink(m.cfg.VerifyUrl, token))
}

func (m *Mailer) SendPasswordResetEmail(ctx context.Context, user domain.User, token string) error {
	e := passwordResetEmail
	if user.Password == nil {
		e = addPasswordEmail
	}
	return m.send(ctx, userAddress(user), e, tokenLink(m.cfg.ResetPasswordUrl, token))
}

func (m *Mailer) SendPasswordChangedEmail(ctx context.Context, user domain.User) error {
	return m.send(ctx, userAddress(user), passwordChangedEmail, m.cfg.ForgotPasswordUrl)
}

func (m *Mailer) SendTotpEnabledEmail(ctx context.Context, user domain.User) error {
	return m.send(ctx, userAddress(user), totpEnabledEmail, m.cfg.ForgotPasswordUrl)
}

func (m *Mailer) SendTotpDisabledEmail(ctx context.Context, user domain.User) error {
	return m.send(ctx, userAddress(user), totpDisabledEmail, m.cfg.ForgotPasswordUrl)
}

func (m *Mailer) SendAccountDeletedEmail(ctx context.Context, user domain.User) error {
	return m.send(ctx, userAddress(user), accountDeletedEmail, "")
}

func (m *Mailer) SendInvitationEmail(ctx context.Context, invitation domain.PendingInvitation, token string) error {
	return m.send(ctx, &mail.Address{Address: invitation.Email}, invitationEmail(invitation), tokenLink(m.cfg.AcceptInvitationUrl, token))
}

func invitationEmail(invitation domain.PendingInvitation) email {
	return email{
		Subject: "You're invited to a Beacon project",
		Intro:   fmt.Sprintf("%s invited you to join a project on Beacon. Accept to see it.", invitation.InvitedByEmail),
		Action:  "Accept invitation",
		Footer:  "If you weren't expecting this invitation, you can ignore this email.",
	}
}

func (m *Mailer) SendOrganizationInvitationEmail(ctx context.Context, invitation domain.PendingOrganizationInvitation, token string) error {
	return m.send(ctx, &mail.Address{Address: invitation.Email}, organizationInvitationEmail(invitation), tokenLink(m.cfg.AcceptOrganizationInvitationUrl, token))
}

func organizationInvitationEmail(invitation domain.PendingOrganizationInvitation) email {
	return email{
		Subject: "You're invited to a Beacon organization",
		Intro:   fmt.Sprintf("%s invited you to join an organization on Beacon with the %s role. Accept to see it.", invitation.InvitedByEmail, invitation.Role),
		Action:  "Accept invitation",
		Footer:  "If you weren't expecting this invitation, you can ignore this email.",
	}
}

func userAddress(user domain.User) *mail.Address {
	if user.EmailVerifiedAt == nil {
		return &mail.Address{Address: user.Email}
	}
	return &mail.Address{Name: user.Name, Address: user.Email}
}

func tokenLink(pageUrl string, token string) string {
	return pageUrl + "?token=" + url.QueryEscape(token)
}

func (m *Mailer) send(ctx context.Context, to *mail.Address, e email, link string) error {
	msg, err := m.message(to, e, link)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), m.timeout)
	defer cancel()
	return m.sender.Send(ctx, msg)
}

func (m *Mailer) message(to *mail.Address, e email, link string) (Message, error) {
	var body strings.Builder
	e.Name = to.Name
	e.Link = link
	if err := m.template.Execute(&body, e); err != nil {
		return Message{}, err
	}
	return Message{From: m.from, To: to, Subject: e.Subject, Html: body.String()}, nil
}
