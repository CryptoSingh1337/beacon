package distributionplane

import (
	"context"
	"errors"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestDisabled(t *testing.T) {
	var disabled Disabled
	ctx := context.Background()

	if err := disabled.PublishFlag(ctx, "checkout", "production", domain.Flag{Key: "new-checkout"}); err != nil {
		t.Fatalf("PublishFlag = %v, want nil", err)
	}
	if _, err := disabled.IssueTokens("api_key:7", "checkout", "production"); !errors.Is(err, domain.ErrDistributionDisabled) {
		t.Fatalf("IssueTokens = %v, want ErrDistributionDisabled", err)
	}
	if _, err := disabled.StreamPosition(ctx, "checkout", "production"); !errors.Is(err, domain.ErrDistributionDisabled) {
		t.Fatalf("StreamPosition = %v, want ErrDistributionDisabled", err)
	}
}
