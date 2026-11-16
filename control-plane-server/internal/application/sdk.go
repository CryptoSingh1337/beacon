package application

import (
	"context"
	"strconv"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type SdkApplicationService struct {
	flags        *service.FlagDomainService
	distribution port.DistributionPlane
}

func NewSdkApplicationService(flags *service.FlagDomainService, distribution port.DistributionPlane) *SdkApplicationService {
	return &SdkApplicationService{flags: flags, distribution: distribution}
}

func (s *SdkApplicationService) GetSdkTokens(_ context.Context, query domain.GetSdkTokensQuery) (domain.SdkTokens, error) {
	subject := "user:" + strconv.FormatUint(query.UserId, 10)
	if query.ApiKeyId != 0 {
		subject = "api_key:" + strconv.FormatUint(query.ApiKeyId, 10)
	}
	return s.distribution.IssueTokens(subject, query.ProjectKey, query.EnvironmentKey)
}

func (s *SdkApplicationService) GetSdkState(ctx context.Context, query domain.GetSdkStateQuery) (domain.SdkState, error) {
	position, err := s.distribution.StreamPosition(ctx, query.ProjectKey, query.EnvironmentKey)
	if err != nil {
		return domain.SdkState{}, err
	}
	flags, err := s.flags.ListActive(ctx, query.EnvironmentId)
	if err != nil {
		return domain.SdkState{}, err
	}
	return domain.SdkState{Position: position, Flags: flags}, nil
}
