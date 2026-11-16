package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	neturl "net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/centrifugal/centrifuge-go"
)

const (
	flagUpserted       = "flag.upserted"
	tokenRefreshMargin = 30 * time.Second
)

type Config struct {
	BeaconUrl      string
	CentrifugoUrl  string
	ApiKey         string
	ProjectKey     string
	EnvironmentKey string
}

type Flag struct {
	Key       string          `json:"key"`
	Type      string          `json:"type"`
	Enabled   bool            `json:"enabled"`
	Rules     []Rule          `json:"rules"`
	Rollout   json.RawMessage `json:"rollout"`
	StartsAt  time.Time       `json:"starts_at"`
	EndsAt    *time.Time      `json:"ends_at"`
	Version   uint64          `json:"version"`
	UpdatedAt *time.Time      `json:"updated_at"`
}

type Rule struct {
	Id         string          `json:"id"`
	Expression *string         `json:"expression"`
	Value      json.RawMessage `json:"value"`
}

type flagEvent struct {
	Type string `json:"type"`
	Flag Flag   `json:"flag"`
}

type sdkTokens struct {
	ConnectionToken   string    `json:"connection_token"`
	SubscriptionToken string    `json:"subscription_token"`
	Channel           string    `json:"channel"`
	ExpiresAt         time.Time `json:"expires_at"`
}

type sdkState struct {
	Offset uint64 `json:"offset"`
	Epoch  string `json:"epoch"`
	Flags  []Flag `json:"flags"`
}

type envelope[T any] struct {
	Data  T `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

type Sync struct {
	config   Config
	http     *http.Client
	tokensMu sync.Mutex
	tokens   *sdkTokens
	flagsMu  sync.Mutex
	flags    map[string]Flag
}

func NewSync(config Config) *Sync {
	return &Sync{config: config, http: &http.Client{Timeout: 10 * time.Second}, flags: map[string]Flag{}}
}

func (s *Sync) currentTokens() (sdkTokens, error) {
	s.tokensMu.Lock()
	defer s.tokensMu.Unlock()
	if s.tokens != nil && time.Until(s.tokens.ExpiresAt) > tokenRefreshMargin {
		return *s.tokens, nil
	}
	tokens, err := request[sdkTokens](s, http.MethodPost, "tokens")
	if err != nil {
		log.Printf("Getting tokens failed: %v", err)
		return sdkTokens{}, err
	}
	s.tokens = &tokens
	log.Printf("Got tokens for %s, valid until %s", tokens.Channel, tokens.ExpiresAt.Local().Format(time.TimeOnly))
	return tokens, nil
}

func (s *Sync) connectionToken(centrifuge.ConnectionTokenEvent) (string, error) {
	tokens, err := s.currentTokens()
	if err != nil {
		return "", err
	}
	return tokens.ConnectionToken, nil
}

func (s *Sync) subscriptionToken(centrifuge.SubscriptionTokenEvent) (string, error) {
	tokens, err := s.currentTokens()
	if err != nil {
		return "", err
	}
	return tokens.SubscriptionToken, nil
}

func (s *Sync) loadState(event centrifuge.SubscriptionGetStateEvent) (centrifuge.StreamPosition, error) {
	state, err := request[sdkState](s, http.MethodGet, "state")
	if err != nil {
		log.Printf("Loading state failed: %v", err)
		return centrifuge.StreamPosition{}, err
	}
	flags := make(map[string]Flag, len(state.Flags))
	for _, flag := range state.Flags {
		flags[flag.Key] = flag
	}
	s.flagsMu.Lock()
	s.flags = flags
	s.flagsMu.Unlock()
	log.Printf("%s channel - Loaded state at offset %d (epoch %s): %d flags", event.Channel, state.Offset, state.Epoch, len(state.Flags))
	s.logFlags()
	return centrifuge.StreamPosition{Offset: state.Offset, Epoch: state.Epoch}, nil
}

func (s *Sync) applyPublication(e centrifuge.PublicationEvent) {
	var event flagEvent
	if err := json.Unmarshal(e.Data, &event); err != nil {
		log.Printf("Skipped publication at offset %d: %v", e.Offset, err)
		return
	}
	if event.Type != flagUpserted {
		log.Printf("Skipped publication at offset %d: unknown type %q", e.Offset, event.Type)
		return
	}
	s.flagsMu.Lock()
	_, known := s.flags[event.Flag.Key]
	s.flags[event.Flag.Key] = event.Flag
	s.flagsMu.Unlock()
	change := "Updated"
	if !known {
		change = "Added"
	}
	log.Printf("%s flag %s from offset %d", change, event.Flag.Key, e.Offset)
	s.logFlags()
}

func (s *Sync) logFlags() {
	s.flagsMu.Lock()
	defer s.flagsMu.Unlock()
	for _, key := range slices.Sorted(maps.Keys(s.flags)) {
		flag := s.flags[key]
		rollout := "none"
		if len(flag.Rollout) > 0 && string(flag.Rollout) != "null" {
			rollout = string(flag.Rollout)
		}
		log.Printf("  %s %s enabled=%t version=%d rules=%d rollout=%s", flag.Key, flag.Type, flag.Enabled, flag.Version, len(flag.Rules), rollout)
	}
}

func request[T any](s *Sync, method string, path string) (T, error) {
	var out envelope[T]
	url := strings.TrimRight(s.config.BeaconUrl, "/") + "/projects/" + neturl.PathEscape(s.config.ProjectKey) + "/sdk/" + neturl.PathEscape(s.config.EnvironmentKey) + "/" + path
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return out.Data, err
	}
	req.Header.Set("Authorization", "Bearer "+s.config.ApiKey)
	req.Header.Set("X-API-Version", "1.0")
	resp, err := s.http.Do(req)
	if err != nil {
		return out.Data, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return out.Data, err
	}
	if resp.StatusCode != http.StatusOK {
		message := strings.TrimSpace(string(body))
		if json.Unmarshal(body, &out) == nil && out.Error != nil {
			message = out.Error.Message
		}
		err := fmt.Errorf("%s %s: %d %s", method, path, resp.StatusCode, message)
		switch resp.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
			return out.Data, fmt.Errorf("%w: %w", centrifuge.ErrUnauthorized, err)
		}
		return out.Data, err
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return out.Data, fmt.Errorf("%s %s: %w", method, path, err)
	}
	return out.Data, nil
}
