package distribution

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"time"

	"github.com/centrifugal/gocent/v4"
	"github.com/centrifugal/gocent/v4/token"
)

const FlagUpserted = "flag.upserted"

type Config struct {
	ApiUrl      string
	ApiKey      string
	TokenSecret string
	TokenTTL    time.Duration
}

type Service struct {
	api      *gocent.Client
	key      token.Key
	tokenTTL time.Duration
}

type Tokens struct {
	Connection   string
	Subscription string
	Channel      string
	ExpiresAt    time.Time
}

type Position struct {
	Offset uint64
	Epoch  string
}

type FlagEvent struct {
	Type string `json:"type"`
	Flag Flag   `json:"flag"`
}

type Flag struct {
	Key       string     `json:"key"`
	Type      string     `json:"type"`
	Enabled   bool       `json:"enabled"`
	Rules     []Rule     `json:"rules"`
	Rollout   *Rollout   `json:"rollout"`
	StartsAt  time.Time  `json:"starts_at"`
	EndsAt    *time.Time `json:"ends_at"`
	Version   uint64     `json:"version"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type Rule struct {
	Id         string          `json:"id"`
	Expression *string         `json:"expression"`
	Value      json.RawMessage `json:"value"`
}

type Rollout struct {
	Type     string        `json:"type"`
	Config   RolloutConfig `json:"config"`
	StartsAt *time.Time    `json:"starts_at,omitempty"`
}

type RolloutConfig struct {
	Schema     string        `json:"schema"`
	Attribute  string        `json:"attribute"`
	Percentage *float64      `json:"percentage,omitempty"`
	Steps      []RolloutStep `json:"steps,omitempty"`
}

type RolloutStep struct {
	AfterMinutes uint64  `json:"after_minutes"`
	Percentage   float64 `json:"percentage"`
}

func New(cfg Config) (*Service, error) {
	if cfg.TokenSecret == "" {
		return nil, errors.New("distribution: token secret is required")
	}
	if cfg.TokenTTL <= 0 {
		return nil, errors.New("distribution: token lifetime must be positive")
	}
	api, err := gocent.New(gocent.Config{APIEndpoint: cfg.ApiUrl, APIKey: cfg.ApiKey, RequestTimeout: 2 * time.Second})
	if err != nil {
		return nil, err
	}
	return &Service{api: api, key: token.HMAC([]byte(cfg.TokenSecret)), tokenTTL: cfg.TokenTTL}, nil
}

func Channel(projectKey string, environmentKey string) string {
	return "flags:" + projectKey + ":" + environmentKey
}

func (s *Service) IssueTokens(subject string, projectKey string, environmentKey string) (Tokens, error) {
	channel := Channel(projectKey, environmentKey)
	expiresAt := time.Now().Add(s.tokenTTL).Truncate(time.Second)
	connection, err := token.Connection(s.key, token.ConnectionClaims{User: subject, ExpiresAt: expiresAt})
	if err != nil {
		return Tokens{}, err
	}
	subscription, err := token.Subscription(s.key, token.SubscriptionClaims{User: subject, Channel: channel, ExpiresAt: expiresAt})
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{Connection: connection, Subscription: subscription, Channel: channel, ExpiresAt: expiresAt}, nil
}

func (s *Service) StreamPosition(ctx context.Context, projectKey string, environmentKey string) (Position, error) {
	result, err := s.api.History(ctx, gocent.HistoryRequest{Channel: Channel(projectKey, environmentKey)})
	if err != nil {
		return Position{}, err
	}
	return Position{Offset: result.Offset, Epoch: result.Epoch}, nil
}

func (s *Service) PublishFlag(ctx context.Context, projectKey string, environmentKey string, flag Flag) error {
	data, err := json.Marshal(FlagEvent{Type: FlagUpserted, Flag: flag})
	if err != nil {
		return err
	}
	_, err = s.api.Publish(context.WithoutCancel(ctx), gocent.PublishRequest{Channel: Channel(projectKey, environmentKey), Data: jsontext.Value(data)})
	return err
}
