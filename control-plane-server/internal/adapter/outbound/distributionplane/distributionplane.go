package distributionplane

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	distribution "github.com/CryptoSingh1337/beacon/distribution-plane"
)

type DistributionPlane struct {
	service *distribution.Service
}

func New(cfg distribution.Config) (*DistributionPlane, error) {
	service, err := distribution.New(cfg)
	if err != nil {
		return nil, err
	}
	return &DistributionPlane{service: service}, nil
}

func (d *DistributionPlane) PublishFlag(ctx context.Context, projectKey string, environmentKey string, flag domain.Flag) error {
	return d.service.PublishFlag(ctx, projectKey, environmentKey, toFlag(flag))
}

func (d *DistributionPlane) IssueTokens(subject string, projectKey string, environmentKey string) (domain.SdkTokens, error) {
	tokens, err := d.service.IssueTokens(subject, projectKey, environmentKey)
	if err != nil {
		return domain.SdkTokens{}, err
	}
	return domain.SdkTokens{
		ConnectionToken:   tokens.Connection,
		SubscriptionToken: tokens.Subscription,
		Channel:           tokens.Channel,
		ExpiresAt:         tokens.ExpiresAt,
	}, nil
}

func (d *DistributionPlane) StreamPosition(ctx context.Context, projectKey string, environmentKey string) (domain.StreamPosition, error) {
	position, err := d.service.StreamPosition(ctx, projectKey, environmentKey)
	if err != nil {
		slog.WarnContext(ctx, "Reading the stream position failed", "project_key", projectKey, "environment_key", environmentKey, "error", err)
		return domain.StreamPosition{}, domain.ErrDistributionUnreachable
	}
	return domain.StreamPosition{Offset: position.Offset, Epoch: position.Epoch}, nil
}

type Disabled struct{}

func (Disabled) PublishFlag(context.Context, string, string, domain.Flag) error {
	return nil
}

func (Disabled) IssueTokens(string, string, string) (domain.SdkTokens, error) {
	return domain.SdkTokens{}, domain.ErrDistributionDisabled
}

func (Disabled) StreamPosition(context.Context, string, string) (domain.StreamPosition, error) {
	return domain.StreamPosition{}, domain.ErrDistributionDisabled
}

func toFlag(flag domain.Flag) distribution.Flag {
	rules := make([]distribution.Rule, 0, len(flag.Rules))
	for _, rule := range flag.Rules {
		rules = append(rules, distribution.Rule{Id: rule.Id, Expression: rule.Expression, Value: json.RawMessage(rule.Value)})
	}
	return distribution.Flag{
		Key:       flag.Key,
		Type:      string(flag.Type),
		Enabled:   flag.Enabled,
		Rules:     rules,
		Rollout:   toRollout(flag.Rollout),
		StartsAt:  flag.StartsAt,
		EndsAt:    flag.EndsAt,
		Version:   flag.Version,
		UpdatedAt: flag.UpdatedAt,
	}
}

func toRollout(rollout *domain.FlagRollout) *distribution.Rollout {
	if rollout == nil {
		return nil
	}
	var steps []distribution.RolloutStep
	for _, step := range rollout.Config.Steps {
		steps = append(steps, distribution.RolloutStep{AfterMinutes: step.AfterMinutes, Percentage: step.Percentage})
	}
	return &distribution.Rollout{
		Type: string(rollout.Type),
		Config: distribution.RolloutConfig{
			Schema:     rollout.Config.Schema,
			Attribute:  rollout.Config.Attribute,
			Percentage: rollout.Config.Percentage,
			Steps:      steps,
		},
		StartsAt: rollout.StartsAt,
	}
}
