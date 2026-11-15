package resendsender

import (
	"context"
	"crypto/rand"
	"errors"
	"strconv"
	"time"

	"github.com/resend/resend-go/v4"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/mailer"
)

const (
	maxAttempts    = 3
	defaultBackoff = time.Second
)

type Sender struct {
	client  *resend.Client
	backoff time.Duration
}

func New(apiKey string) *Sender {
	return &Sender{client: resend.NewClient(apiKey), backoff: defaultBackoff}
}

func (s *Sender) Send(ctx context.Context, msg mailer.Message) error {
	request := &resend.SendEmailRequest{
		From:    msg.From.String(),
		To:      []string{msg.To.Address},
		Subject: msg.Subject,
		Html:    msg.Html,
	}
	options := &resend.SendEmailOptions{IdempotencyKey: rand.Text()}
	for attempt := 1; ; attempt++ {
		_, err := s.client.Emails.SendWithOptions(ctx, request, options)
		if err == nil {
			return nil
		}
		wait, retry := s.retryAfter(err, attempt)
		if !retry || attempt == maxAttempts || ctx.Err() != nil {
			return err
		}
		if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < wait {
			return err
		}
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return err
		}
	}
}

func (s *Sender) retryAfter(err error, attempt int) (time.Duration, bool) {
	backoff := time.Duration(attempt) * s.backoff
	var rateLimited *resend.RateLimitError
	if errors.As(err, &rateLimited) {
		if seconds, parseErr := strconv.Atoi(rateLimited.RetryAfter); parseErr == nil && seconds >= 0 {
			return time.Duration(seconds) * time.Second, true
		}
		return backoff, true
	}
	var failed *resend.ResendError
	if errors.As(err, &failed) {
		return backoff, failed.StatusCode >= 500
	}
	return backoff, true
}
