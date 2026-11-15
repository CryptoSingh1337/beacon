package service

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeChangeRequests struct {
	requests            map[uint64]domain.ChangeRequest
	nextId              uint64
	filter              domain.ChangeRequestFilter
	deletedEnvironments []uint64
	deletedProjects     []uint64
}

func (f *fakeChangeRequests) Create(_ context.Context, request domain.ChangeRequest) (domain.ChangeRequest, error) {
	f.nextId++
	request.Id = f.nextId
	f.requests[request.Id] = request
	return request, nil
}

func (f *fakeChangeRequests) FindPageByProject(_ context.Context, projectId uint64, filter domain.ChangeRequestFilter, _ domain.PageRequest) (domain.Page[domain.ChangeRequestWithActors], error) {
	f.filter = filter
	page := domain.Page[domain.ChangeRequestWithActors]{Items: []domain.ChangeRequestWithActors{}}
	for _, id := range slices.Sorted(maps.Keys(f.requests)) {
		if stored := f.requests[id]; stored.ProjectId == projectId {
			page.Items = append(page.Items, domain.ChangeRequestWithActors{ChangeRequest: stored})
		}
	}
	return page, nil
}

func (f *fakeChangeRequests) FindById(_ context.Context, projectId uint64, id uint64) (domain.ChangeRequestWithActors, error) {
	stored, ok := f.requests[id]
	if !ok || stored.IsDeleted || stored.ProjectId != projectId {
		return domain.ChangeRequestWithActors{}, domain.ErrNotFound
	}
	return domain.ChangeRequestWithActors{ChangeRequest: stored, Author: domain.AuditActor{UserId: stored.CreatedBy}}, nil
}

func (f *fakeChangeRequests) FindPending(_ context.Context, projectId uint64, environmentId *uint64) ([]domain.ChangeRequest, error) {
	var pending []domain.ChangeRequest
	for _, id := range slices.Sorted(maps.Keys(f.requests)) {
		stored := f.requests[id]
		sameEnvironment := (stored.EnvironmentId == nil && environmentId == nil) || (stored.EnvironmentId != nil && environmentId != nil && *stored.EnvironmentId == *environmentId)
		if !stored.IsDeleted && stored.ProjectId == projectId && sameEnvironment && stored.Status == domain.ChangeRequestPending {
			pending = append(pending, stored)
		}
	}
	return pending, nil
}

func (f *fakeChangeRequests) SetStatus(ctx context.Context, projectId uint64, id uint64, status domain.ChangeRequestStatus, updatedBy uint64) error {
	found, err := f.FindById(ctx, projectId, id)
	if err != nil {
		return err
	}
	stored := found.ChangeRequest
	stored.Status, stored.UpdatedBy = status, &updatedBy
	f.requests[id] = stored
	return nil
}

func (f *fakeChangeRequests) DeleteByEnvironment(_ context.Context, _ uint64, environmentId uint64, _ uint64) error {
	f.deletedEnvironments = append(f.deletedEnvironments, environmentId)
	return nil
}

func (f *fakeChangeRequests) DeleteByProjects(_ context.Context, projectIds []uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectIds...)
	return nil
}

type changeRequestFixture struct {
	svc          *ChangeRequestDomainService
	requests     *fakeChangeRequests
	environments *fakeEnvironments
}

func newChangeRequestFixture() changeRequestFixture {
	f := changeRequestFixture{
		requests: &fakeChangeRequests{requests: map[uint64]domain.ChangeRequest{}},
		environments: &fakeEnvironments{environments: map[uint64]domain.Environment{
			4: {Id: 4, ProjectId: 5, Key: "production", Protected: true},
			6: {Id: 6, ProjectId: 5, Key: "staging", Protected: true},
			7: {Id: 7, ProjectId: 5, Key: "dev"},
		}},
	}
	f.svc = NewChangeRequestDomainService(f.requests, f.environments)
	f.svc.now = func() time.Time { return now }
	return f
}

func changeRequestAccess(actions []string, resources ...string) domain.Access {
	return domain.Access{ProjectId: 5, ProjectKey: "checkout", Documents: []domain.PolicyDocument{{
		Schema:     domain.PolicySchema,
		Statements: []domain.Statement{{Effect: domain.ALLOW, Actions: actions, Resources: resources}},
	}}}
}

const (
	productionResource = "project/checkout/environment/production"
	stagingResource    = "project/checkout/environment/staging"
)

var (
	production = domain.Environment{Id: 4, ProjectId: 5, Key: "production", Protected: true}
	staging    = domain.Environment{Id: 6, ProjectId: 5, Key: "staging", Protected: true}
)

func productionRequest(author uint64) domain.ChangeRequest {
	return domain.ChangeRequest{Id: 9, ProjectId: 5, EnvironmentId: new(uint64(4)), Type: domain.ChangeRequestFlagPatch, Status: domain.ChangeRequestPending, TargetName: "dark", CreatedBy: author}
}

func TestRaiseChangeRequest(t *testing.T) {
	f := newChangeRequestFixture()
	raised, err := f.svc.Raise(context.Background(), domain.ChangeRequest{
		ProjectId:     5,
		EnvironmentId: new(uint64(4)),
		Type:          domain.ChangeRequestFlagPatch,
		TargetName:    "dark",
		Change:        domain.ChangeRequestChange{FlagId: 7, Version: 3},
		CreatedBy:     3,
	})
	if err != nil {
		t.Fatalf("Raise: %v", err)
	}
	if raised.Id == 0 || raised.Status != domain.ChangeRequestPending || raised.Change.Schema != domain.ChangeRequestSchema || !raised.CreatedAt.Equal(now) || raised.Author.UserId != 3 {
		t.Fatalf("raised = %+v, want a pending v1 request by user 3 at now", raised)
	}
}

func flagRequest(id uint64, environmentId uint64, requestType domain.ChangeRequestType, targetName string, change domain.ChangeRequestChange) domain.ChangeRequest {
	return domain.ChangeRequest{Id: id, ProjectId: 5, EnvironmentId: new(environmentId), Type: requestType, Status: domain.ChangeRequestPending, TargetName: targetName, Change: change, CreatedBy: 3}
}

func segmentRequest(id uint64, segmentId uint64, key string) domain.ChangeRequest {
	return domain.ChangeRequest{Id: id, ProjectId: 5, Type: domain.ChangeRequestSegmentUpdate, Status: domain.ChangeRequestPending, TargetName: key, Change: domain.ChangeRequestChange{SegmentId: segmentId}, CreatedBy: 3}
}

func resolvedRequest(request domain.ChangeRequest, status domain.ChangeRequestStatus) domain.ChangeRequest {
	request.Status = status
	return request
}

func TestRaiseChangeRequest_OnePendingPerTarget(t *testing.T) {
	editDark := flagRequest(12, 4, domain.ChangeRequestFlagUpdate, "dark", domain.ChangeRequestChange{FlagId: 7, Version: 3})
	turnDarkOff := flagRequest(0, 4, domain.ChangeRequestFlagPatch, "dark", domain.ChangeRequestChange{FlagId: 7, Version: 3, Enabled: new(false)})
	tests := []struct {
		name    string
		waiting []domain.ChangeRequest
		raise   domain.ChangeRequest
		want    string
	}{
		{"same flag by the same author", []domain.ChangeRequest{editDark}, turnDarkOff, "dark: a change request is already pending (#12)"},
		{
			"one of several flags",
			[]domain.ChangeRequest{flagRequest(12, 4, domain.ChangeRequestFlagDelete, "beta", domain.ChangeRequestChange{FlagId: 8, Key: "beta", Version: 1})},
			flagRequest(0, 4, domain.ChangeRequestFlagArchive, "2 flags", domain.ChangeRequestChange{Flags: []domain.ChangeRequestFlag{{Id: 7, Key: "dark", Version: 3}, {Id: 8, Key: "beta", Version: 1}}}),
			"beta: a change request is already pending (#12)",
		},
		{
			"create of a key being promoted",
			[]domain.ChangeRequest{flagRequest(12, 4, domain.ChangeRequestFlagPromote, "dark", domain.ChangeRequestChange{SourceEnvironmentId: 6, Flags: []domain.ChangeRequestFlag{{Key: "dark", Version: 2}}})},
			flagRequest(0, 4, domain.ChangeRequestFlagCreate, "dark", domain.ChangeRequestChange{Key: "dark"}),
			"dark: a change request is already pending (#12)",
		},
		{"same segment", []domain.ChangeRequest{segmentRequest(12, 3, "beta-riders")}, segmentRequest(0, 3, "beta-riders"), "beta-riders: a change request is already pending (#12)"},
		{"another flag", []domain.ChangeRequest{editDark}, flagRequest(0, 4, domain.ChangeRequestFlagPatch, "beta", domain.ChangeRequestChange{FlagId: 8, Version: 1, Enabled: new(true)}), ""},
		{"same key in another environment", []domain.ChangeRequest{flagRequest(12, 6, domain.ChangeRequestFlagUpdate, "dark", domain.ChangeRequestChange{FlagId: 17, Version: 1})}, turnDarkOff, ""},
		{"only resolved requests", []domain.ChangeRequest{resolvedRequest(editDark, domain.ChangeRequestApplied), resolvedRequest(flagRequest(13, 4, domain.ChangeRequestFlagPatch, "dark", domain.ChangeRequestChange{FlagId: 7}), domain.ChangeRequestClosed)}, turnDarkOff, ""},
		{"another segment", []domain.ChangeRequest{segmentRequest(12, 3, "beta-riders")}, segmentRequest(0, 4, "staff"), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newChangeRequestFixture()
			f.requests.nextId = 20
			for _, waiting := range tt.waiting {
				f.requests.requests[waiting.Id] = waiting
			}
			_, err := f.svc.Raise(context.Background(), tt.raise)
			if tt.want == "" {
				if err != nil {
					t.Fatalf("Raise: %v", err)
				}
				return
			}
			if !errors.Is(err, domain.ErrChangeRequestPending) || err.Error() != tt.want {
				t.Fatalf("Raise err = %v, want %q", err, tt.want)
			}
			if len(f.requests.requests) != len(tt.waiting) {
				t.Fatalf("requests = %+v, want nothing raised", f.requests.requests)
			}
		})
	}
}

func TestListChangeRequests_OnlyReadableEnvironments(t *testing.T) {
	f := newChangeRequestFixture()
	query := domain.ListChangeRequestsQuery{
		Access:        changeRequestAccess([]string{domain.EnvironmentRead}, stagingResource),
		Status:        domain.ChangeRequestPending,
		EnvironmentId: new(uint64(6)),
		Page:          domain.PageRequest{Limit: 10},
	}
	if _, err := f.svc.List(context.Background(), query); err != nil {
		t.Fatalf("List: %v", err)
	}
	if !slices.Equal(f.requests.filter.ReadableEnvironmentIds, []uint64{6}) || f.requests.filter.Status != domain.ChangeRequestPending || *f.requests.filter.EnvironmentId != 6 {
		t.Fatalf("filter = %+v, want status, environment and only the readable environment", f.requests.filter)
	}
}

func TestGetChangeRequest_Visibility(t *testing.T) {
	f := newChangeRequestFixture()
	f.requests.requests[1] = domain.ChangeRequest{Id: 1, ProjectId: 5, EnvironmentId: new(uint64(4))}
	f.requests.requests[2] = domain.ChangeRequest{Id: 2, ProjectId: 5}
	tests := []struct {
		name   string
		access domain.Access
		id     uint64
		want   error
	}{
		{"flag request in a readable environment", changeRequestAccess([]string{domain.EnvironmentRead}, productionResource), 1, nil},
		{"flag request in another environment", changeRequestAccess([]string{domain.EnvironmentRead}, stagingResource), 1, domain.ErrNotFound},
		{"segment request needs no environment", changeRequestAccess([]string{domain.ProjectRead}, "project/checkout"), 2, nil},
		{"unknown request", ownerAccessFor(), 99, domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := f.svc.Get(context.Background(), domain.GetChangeRequestQuery{Access: tt.access, ChangeRequestId: tt.id}); !errors.Is(err, tt.want) {
				t.Fatalf("Get err = %v, want %v", err, tt.want)
			}
		})
	}
}

func ownerAccessFor() domain.Access {
	return domain.Access{ProjectId: 5, ProjectKey: "checkout", Owner: true}
}

func TestGetPending(t *testing.T) {
	f := newChangeRequestFixture()
	f.requests.requests[1] = domain.ChangeRequest{Id: 1, ProjectId: 5, Status: domain.ChangeRequestPending}
	f.requests.requests[2] = domain.ChangeRequest{Id: 2, ProjectId: 5, Status: domain.ChangeRequestApplied}
	f.requests.requests[3] = domain.ChangeRequest{Id: 3, ProjectId: 5, Status: domain.ChangeRequestClosed}
	f.requests.requests[4] = domain.ChangeRequest{Id: 4, ProjectId: 5, Status: domain.ChangeRequestPending, EnvironmentId: new(uint64(4))}
	tests := []struct {
		name   string
		id     uint64
		access domain.Access
		want   error
	}{
		{"pending", 1, ownerAccessFor(), nil},
		{"applied", 2, ownerAccessFor(), domain.ErrChangeRequestNotPending},
		{"closed", 3, ownerAccessFor(), domain.ErrChangeRequestNotPending},
		{"environment the user can't read", 4, changeRequestAccess([]string{domain.ChangeRequestApprove}, productionResource), domain.ErrNotFound},
		{"unknown", 99, ownerAccessFor(), domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := f.svc.GetPending(context.Background(), tt.access, tt.id); !errors.Is(err, tt.want) {
				t.Fatalf("GetPending err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestAuthorizeApproval(t *testing.T) {
	segmentRequest := domain.ChangeRequest{Id: 9, ProjectId: 5, Type: domain.ChangeRequestSegmentUpdate, CreatedBy: 3}
	approve := []string{domain.ChangeRequestApprove}
	tests := []struct {
		name         string
		access       domain.Access
		userId       uint64
		request      domain.ChangeRequest
		environments []domain.Environment
		want         error
	}{
		{"approver in the environment", changeRequestAccess(approve, productionResource), 8, productionRequest(3), nil, nil},
		{"author with the action", changeRequestAccess(approve, productionResource), 3, productionRequest(3), nil, domain.ErrForbidden},
		{"author who is an owner", ownerAccessFor(), 3, productionRequest(3), nil, nil},
		{"another owner", ownerAccessFor(), 8, productionRequest(3), nil, nil},
		{"approver in another environment", changeRequestAccess(approve, stagingResource), 8, productionRequest(3), nil, domain.ErrForbidden},
		{"no action", changeRequestAccess([]string{domain.FlagUpdate}, productionResource), 8, productionRequest(3), nil, domain.ErrForbidden},
		{"segment in the approver's environment", changeRequestAccess(approve, productionResource), 8, segmentRequest, []domain.Environment{production}, nil},
		{"segment in every approver's environment", changeRequestAccess(approve, productionResource, stagingResource), 8, segmentRequest, []domain.Environment{production, staging}, nil},
		{"segment also in another protected environment", changeRequestAccess(approve, productionResource), 8, segmentRequest, []domain.Environment{production, staging}, domain.ErrForbidden},
		{"segment no longer used, with segment:manage", changeRequestAccess([]string{domain.SegmentManage}, "project/checkout"), 8, segmentRequest, nil, nil},
		{"segment no longer used, without it", changeRequestAccess(approve, productionResource), 8, segmentRequest, nil, domain.ErrForbidden},
		{"segment author", changeRequestAccess(approve, productionResource), 3, segmentRequest, []domain.Environment{production}, domain.ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newChangeRequestFixture()
			if err := f.svc.AuthorizeApproval(context.Background(), tt.access, tt.userId, tt.request, tt.environments); !errors.Is(err, tt.want) {
				t.Fatalf("AuthorizeApproval err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestAuthorizeClose(t *testing.T) {
	tests := []struct {
		name   string
		access domain.Access
		userId uint64
		want   error
	}{
		{"author without the action", changeRequestAccess([]string{domain.FlagUpdate}, productionResource), 3, nil},
		{"approver", changeRequestAccess([]string{domain.ChangeRequestApprove}, productionResource), 8, nil},
		{"owner", ownerAccessFor(), 8, nil},
		{"someone else", changeRequestAccess([]string{domain.FlagUpdate}, productionResource), 8, domain.ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newChangeRequestFixture()
			if err := f.svc.AuthorizeClose(context.Background(), tt.access, tt.userId, productionRequest(3), nil); !errors.Is(err, tt.want) {
				t.Fatalf("AuthorizeClose err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestResolveChangeRequest(t *testing.T) {
	f := newChangeRequestFixture()
	f.requests.requests[9] = productionRequest(3)
	resolved, err := f.svc.Resolve(context.Background(), f.requests.requests[9], domain.ChangeRequestApplied, 8)
	if err != nil || resolved.Status != domain.ChangeRequestApplied || *resolved.UpdatedBy != 8 {
		t.Fatalf("Resolve = %+v, %v, want applied by user 8", resolved, err)
	}
}

func TestCheckUnchanged(t *testing.T) {
	stored := domain.Flag{Id: 1, EnvironmentId: 4, Key: "dark", Version: 3, Enabled: false, Temporary: true, Tags: []string{"web"}}
	expected := []domain.ChangeRequestFlag{{Id: 1, Key: "dark", Version: 3}}
	tests := []struct {
		name     string
		expected []domain.ChangeRequestFlag
		before   *domain.FlagPatch
		want     error
	}{
		{"same version", expected, nil, nil},
		{"new version", []domain.ChangeRequestFlag{{Id: 1, Key: "dark", Version: 2}}, nil, domain.ErrFlagChanged},
		{"flag gone", []domain.ChangeRequestFlag{{Id: 99, Key: "gone", Version: 1}}, nil, domain.ErrFlagChanged},
		{"same patched fields", expected, &domain.FlagPatch{Enabled: new(false), Tags: []string{"web"}, Temporary: new(true)}, nil},
		{"turned on since", expected, &domain.FlagPatch{Enabled: new(true)}, domain.ErrFlagChanged},
		{"tags changed since", expected, &domain.FlagPatch{Tags: []string{}}, domain.ErrFlagChanged},
		{"lifetime changed since", expected, &domain.FlagPatch{Temporary: new(false)}, domain.ErrFlagChanged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			f.flags.flags[1] = stored
			locked, err := f.svc.CheckUnchanged(context.Background(), 4, tt.expected, tt.before)
			if !errors.Is(err, tt.want) {
				t.Fatalf("CheckUnchanged err = %v, want %v", err, tt.want)
			}
			if tt.want == nil && (len(locked) != 1 || locked[0].Key != "dark") {
				t.Fatalf("CheckUnchanged = %+v, want the locked flag", locked)
			}
		})
	}
}

func TestSegmentVersions(t *testing.T) {
	f := newFlagFixture()
	versions, err := f.svc.SegmentVersions(context.Background(), 5, []string{"beta-riders"})
	if err != nil || !slices.Equal(versions, []domain.ChangeRequestSegment{{Id: 1, Key: "beta-riders", Version: 1}}) {
		t.Fatalf("SegmentVersions = %+v, %v, want beta-riders at version 1", versions, err)
	}
	none, err := f.svc.SegmentVersions(context.Background(), 5, nil)
	if err != nil || len(none) != 0 || len(f.segments.keyLookups) != 1 {
		t.Fatalf("SegmentVersions without keys = %+v, %v after %d lookups, want nothing and no lookup", none, err, len(f.segments.keyLookups))
	}
}

func TestCheckSegmentsUnchanged(t *testing.T) {
	recorded := []domain.ChangeRequestSegment{{Id: 1, Key: "beta-riders", Version: 1}}
	tests := []struct {
		name     string
		expected []domain.ChangeRequestSegment
		change   func(segments *fakeSegments)
		want     error
	}{
		{"same version", recorded, func(*fakeSegments) {}, nil},
		{"none recorded", nil, func(segments *fakeSegments) { segments.segments = map[uint64]domain.Segment{} }, nil},
		{"edited since", recorded, func(segments *fakeSegments) {
			segment := segments.segments[1]
			segment.Version = 2
			segments.segments[1] = segment
		}, domain.ErrSegmentChanged},
		{"deleted since", recorded, func(segments *fakeSegments) {
			segment := segments.segments[1]
			segment.IsDeleted = true
			segments.segments[1] = segment
		}, domain.ErrSegmentChanged},
		{"deleted and created again", recorded, func(segments *fakeSegments) {
			segment := segments.segments[1]
			segment.IsDeleted = true
			segments.segments[1] = segment
			segment.Id, segment.IsDeleted = 2, false
			segments.segments[2] = segment
			segments.nextId = 2
		}, domain.ErrSegmentChanged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			tt.change(f.segments)
			err := f.svc.CheckSegmentsUnchanged(context.Background(), 5, tt.expected)
			if !errors.Is(err, tt.want) {
				t.Fatalf("CheckSegmentsUnchanged err = %v, want %v", err, tt.want)
			}
			if tt.want != nil && err.Error() != "beta-riders: segment was changed since you read it" {
				t.Fatalf("CheckSegmentsUnchanged err = %q, want it to name the segment", err)
			}
		})
	}
}

func TestCheckSourcesUnchanged(t *testing.T) {
	recorded := []domain.ChangeRequestFlag{
		{Key: "checkout", Version: 4, TargetVersion: new(uint64(2)), Tags: []string{"pricing"}},
		{Key: "tips", Version: 1, Temporary: true},
	}
	tests := []struct {
		name   string
		change func(source *domain.Flag)
		want   error
	}{
		{"unchanged", func(*domain.Flag) {}, nil},
		{"tags changed since", func(source *domain.Flag) { source.Tags = []string{"pricing", "web"} }, domain.ErrFlagChanged},
		{"lifetime changed since", func(source *domain.Flag) { source.Temporary = true }, domain.ErrFlagChanged},
		{"updated since", func(source *domain.Flag) { source.Version = 5 }, domain.ErrFlagChanged},
		{"deleted since", func(source *domain.Flag) { source.IsDeleted = true }, domain.ErrFlagChanged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newPromotionFixture()
			source := f.flags.flags[1]
			tt.change(&source)
			f.flags.flags[1] = source
			err := f.svc.CheckSourcesUnchanged(context.Background(), 6, recorded)
			if !errors.Is(err, tt.want) {
				t.Fatalf("CheckSourcesUnchanged err = %v, want %v", err, tt.want)
			}
			if tt.want != nil && err.Error() != "checkout: flag was changed since you read it" {
				t.Fatalf("CheckSourcesUnchanged err = %q, want it to name the flag", err)
			}
		})
	}
}

func TestFlagChecks_ReturnWhatARequestRecords(t *testing.T) {
	f := newFlagFixture()
	command := createFlagCommand("beta", domain.BOOLEAN, "true")
	command.ProjectId = 5
	command.Rules = []domain.FlagRule{{Expression: new(`in segment "beta-riders"`), Value: "true"}, {Value: "false"}}
	checked, err := f.svc.CheckCreate(context.Background(), command)
	if err != nil || !slices.Equal(checked.SegmentKeys, []string{"beta-riders"}) {
		t.Fatalf("CheckCreate = %+v, %v, want the segments its rules name", checked, err)
	}
	p := newPromotionFixture()
	promoted, err := p.svc.CheckPromote(context.Background(), promoteCommand())
	if err != nil || len(promoted) != 2 || promoted[0].Key != "checkout" || !slices.Equal(promoted[0].Tags, []string{"pricing"}) || promoted[0].Temporary ||
		promoted[1].Key != "tips" || !promoted[1].Temporary {
		t.Fatalf("CheckPromote = %+v, %v, want the sources' tags and lifetimes in request order", promoted, err)
	}
	if len(p.flags.flags) != 3 || len(p.versions.versions) != 0 {
		t.Fatalf("flags = %+v, versions = %+v, want nothing written", p.flags.flags, p.versions.versions)
	}
}

func TestFlagChecks_CarryTheStoredKey(t *testing.T) {
	f := newFlagFixture()
	created, err := f.svc.Create(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "true"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	update := domain.UpdateFlagCommand{UserId: 3, ProjectId: 5, EnvironmentId: 4, FlagId: created.Id, Version: created.Version, Name: "New", Rules: []domain.FlagRule{{Value: "true"}}, StartsAt: now}
	if checked, err := f.svc.CheckUpdate(context.Background(), update); err != nil || checked.Key != "dark" {
		t.Fatalf("CheckUpdate = %+v, %v, want the flag's key", checked, err)
	}
	restore := domain.RestoreFlagVersionCommand{UserId: 3, ProjectId: 5, EnvironmentId: 4, FlagId: created.Id, Version: created.Version, RestoreVersion: created.Version}
	if checked, err := f.svc.CheckRestore(context.Background(), restore); err != nil || checked.Key != "dark" {
		t.Fatalf("CheckRestore = %+v, %v, want the flag's key", checked, err)
	}
}

func TestFlagChecks_ValidateWithoutWriting(t *testing.T) {
	archived := now
	stored := map[uint64]domain.Flag{
		1: {Id: 1, EnvironmentId: 4, Key: "dark", Name: "Dark", Type: domain.BOOLEAN, Version: 3, StartsAt: now},
		2: {Id: 2, EnvironmentId: 4, Key: "old", Name: "Old", Type: domain.BOOLEAN, Version: 1, StartsAt: now, ArchivedAt: &archived},
		3: {Id: 3, EnvironmentId: 4, Key: "on", Name: "On", Type: domain.BOOLEAN, Version: 1, StartsAt: now, Enabled: true},
	}
	update := func(version uint64, flagId uint64) domain.UpdateFlagCommand {
		return domain.UpdateFlagCommand{UserId: 3, ProjectId: 5, EnvironmentId: 4, FlagId: flagId, Version: version, Name: "New", Rules: []domain.FlagRule{{Value: "true"}}, StartsAt: now}
	}
	patch := domain.FlagPatch{Enabled: new(true)}
	tests := []struct {
		name  string
		check func(f flagFixture) error
		want  error
	}{
		{"create", func(f flagFixture) error {
			_, err := f.svc.CheckCreate(context.Background(), createFlagCommand("new", domain.BOOLEAN, "true"))
			return err
		}, nil},
		{"create with a taken key", func(f flagFixture) error {
			_, err := f.svc.CheckCreate(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "true"))
			return err
		}, domain.ErrFlagKeyTaken},
		{"create with a wrong value", func(f flagFixture) error {
			_, err := f.svc.CheckCreate(context.Background(), createFlagCommand("new", domain.BOOLEAN, `"text"`))
			return err
		}, domain.ErrInvalidInput},
		{"update", func(f flagFixture) error { _, err := f.svc.CheckUpdate(context.Background(), update(3, 1)); return err }, nil},
		{"update from a stale version", func(f flagFixture) error { _, err := f.svc.CheckUpdate(context.Background(), update(2, 1)); return err }, domain.ErrFlagChanged},
		{"update of an archived flag", func(f flagFixture) error { _, err := f.svc.CheckUpdate(context.Background(), update(1, 2)); return err }, domain.ErrFlagArchived},
		{"patch", func(f flagFixture) error {
			_, _, err := f.svc.CheckPatch(context.Background(), domain.PatchFlagCommand{EnvironmentId: 4, FlagId: 1, Patch: patch})
			return err
		}, nil},
		{"patch of an archived flag", func(f flagFixture) error {
			_, _, err := f.svc.CheckPatch(context.Background(), domain.PatchFlagCommand{EnvironmentId: 4, FlagId: 2, Patch: patch})
			return err
		}, domain.ErrFlagArchived},
		{"patch with a bad tag", func(f flagFixture) error {
			_, _, err := f.svc.CheckPatch(context.Background(), domain.PatchFlagCommand{EnvironmentId: 4, FlagId: 1, Patch: domain.FlagPatch{Tags: []string{"NOT VALID"}}})
			return err
		}, domain.ErrInvalidInput},
		{"archive", func(f flagFixture) error {
			_, err := f.svc.CheckArchive(context.Background(), domain.ArchiveFlagsCommand{EnvironmentId: 4, FlagIds: []uint64{1}})
			return err
		}, nil},
		{"archive of a flag that is on", func(f flagFixture) error {
			_, err := f.svc.CheckArchive(context.Background(), domain.ArchiveFlagsCommand{EnvironmentId: 4, FlagIds: []uint64{3}})
			return err
		}, domain.ErrFlagEnabled},
		{"unarchive", func(f flagFixture) error {
			_, err := f.svc.CheckUnarchive(context.Background(), domain.UnarchiveFlagsCommand{EnvironmentId: 4, FlagIds: []uint64{2}})
			return err
		}, nil},
		{"delete", func(f flagFixture) error {
			_, err := f.svc.CheckDelete(context.Background(), domain.DeleteFlagCommand{EnvironmentId: 4, FlagId: 1})
			return err
		}, nil},
		{"delete of an unknown flag", func(f flagFixture) error {
			_, err := f.svc.CheckDelete(context.Background(), domain.DeleteFlagCommand{EnvironmentId: 4, FlagId: 99})
			return err
		}, domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			f.flags.flags = maps.Clone(stored)
			f.flags.nextId = 3
			if err := tt.check(f); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.flags.flags) != len(stored) || f.flags.flags[1].Name != "Dark" || f.flags.flags[1].Enabled || f.flags.flags[2].ArchivedAt == nil || f.flags.flags[1].ArchivedAt != nil || len(f.versions.versions) != 0 {
				t.Fatalf("flags = %+v, versions = %+v, want nothing written", f.flags.flags, f.versions.versions)
			}
		})
	}
}

func TestProtected(t *testing.T) {
	f := newFlagFixture()
	f.environments.environments[4] = domain.Environment{Id: 4, ProjectId: 5, Key: "production", Protected: true}
	if protected, err := f.svc.Protected(context.Background(), 5, 4); err != nil || !protected {
		t.Fatalf("Protected(production) = %v, %v, want true", protected, err)
	}
	if protected, err := f.svc.Protected(context.Background(), 5, 6); err != nil || protected {
		t.Fatalf("Protected(staging) = %v, %v, want false", protected, err)
	}
	if _, err := f.svc.Protected(context.Background(), 5, 99); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Protected(unknown) err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestApprovedRollout(t *testing.T) {
	past, future := now.Add(-72*time.Hour), now.Add(time.Hour)
	gradual := func(startsAt *time.Time) *domain.FlagRollout {
		return &domain.FlagRollout{Type: domain.GRADUAL, StartsAt: startsAt}
	}
	tests := []struct {
		name    string
		rollout *domain.FlagRollout
		stored  *domain.FlagRollout
		want    *time.Time
	}{
		{"new ramp whose start has passed starts at approval", gradual(&past), nil, &now},
		{"changed ramp whose start has passed starts at approval", gradual(&past), gradual(new(past.Add(-time.Hour))), &now},
		{"future start stays", gradual(&future), nil, &future},
		{"the flag's own start stays", gradual(&past), gradual(&past), &past},
		{"a percentage rollout has no start", &domain.FlagRollout{Type: domain.PERCENTAGE}, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rollout := newFlagFixture().svc.ApprovedRollout(tt.rollout, tt.stored)
			if (rollout.StartsAt == nil) != (tt.want == nil) || (tt.want != nil && !rollout.StartsAt.Equal(*tt.want)) {
				t.Fatalf("starts_at = %v, want %v", rollout.StartsAt, tt.want)
			}
		})
	}
	if rollout := newFlagFixture().svc.ApprovedRollout(nil, nil); rollout != nil {
		t.Fatalf("no rollout = %v, want nil", rollout)
	}
}

func TestProtectedEnvironments(t *testing.T) {
	uses, other := []string{"beta-riders"}, []string{"staff"}
	tests := []struct {
		name      string
		protected []uint64
		flags     map[uint64]domain.Flag
		want      []uint64
	}{
		{"used in a protected environment", []uint64{2}, map[uint64]domain.Flag{1: {Id: 1, EnvironmentId: 2, SegmentKeys: uses}}, []uint64{2}},
		{"used by an archived flag there", []uint64{2}, map[uint64]domain.Flag{1: {Id: 1, EnvironmentId: 2, ArchivedAt: new(now), SegmentKeys: uses}}, []uint64{2}},
		{"used in both, both protected", []uint64{1, 2}, map[uint64]domain.Flag{
			1: {Id: 1, EnvironmentId: 1, SegmentKeys: uses},
			2: {Id: 2, EnvironmentId: 2, SegmentKeys: uses},
		}, []uint64{1, 2}},
		{"used only outside the protected environment", []uint64{2}, map[uint64]domain.Flag{1: {Id: 1, EnvironmentId: 1, SegmentKeys: uses}}, nil},
		{"not used there", []uint64{2}, map[uint64]domain.Flag{1: {Id: 1, EnvironmentId: 2, SegmentKeys: other}}, nil},
		{"nothing protected", nil, map[uint64]domain.Flag{1: {Id: 1, EnvironmentId: 2, SegmentKeys: uses}}, nil},
		{"used by a deleted flag", []uint64{2}, map[uint64]domain.Flag{1: {Id: 1, EnvironmentId: 2, IsDeleted: true, SegmentKeys: uses}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newSegmentFixture()
			segment := f.create(t, "beta-riders")
			for _, id := range tt.protected {
				environment := f.environments.environments[id]
				environment.Protected = true
				f.environments.environments[id] = environment
			}
			f.flags.flags = tt.flags
			environments, err := f.svc.ProtectedEnvironments(context.Background(), 5, segment.Id)
			if err != nil {
				t.Fatalf("ProtectedEnvironments: %v", err)
			}
			got := []uint64{}
			for _, environment := range environments {
				got = append(got, environment.Id)
			}
			if !slices.Equal(got, append([]uint64{}, tt.want...)) {
				t.Fatalf("environments = %v, want %v", got, tt.want)
			}
		})
	}
	f := newSegmentFixture()
	if _, err := f.svc.ProtectedEnvironments(context.Background(), 5, 99); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown segment err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestCheckSegmentUpdate_ValidatesWithoutWriting(t *testing.T) {
	f := newSegmentFixture()
	segment := f.create(t, "beta-riders")
	command := domain.UpdateSegmentCommand{UserId: 4, ProjectId: 5, SegmentId: segment.Id, Version: 1, Name: "Beta", Expression: `Rider.beta == false`}
	checked, err := f.svc.CheckUpdate(context.Background(), command)
	if err != nil || checked.Key != "beta-riders" {
		t.Fatalf("CheckUpdate = %+v, %v, want the segment's key", checked, err)
	}
	if got := f.segments.segments[segment.Id]; got.Name != "Beta riders" || got.Version != 1 {
		t.Fatalf("segment = %+v, want it unchanged", got)
	}
	stale := command
	stale.Version = 7
	if _, err := f.svc.CheckUpdate(context.Background(), stale); !errors.Is(err, domain.ErrSegmentChanged) {
		t.Fatalf("stale version err = %v, want %v", err, domain.ErrSegmentChanged)
	}
	nested := command
	nested.Expression = `in segment "staff"`
	if _, err := f.svc.CheckUpdate(context.Background(), nested); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("nested segment err = %v, want %v", err, domain.ErrInvalidInput)
	}
}

func TestSetEnvironmentProtection(t *testing.T) {
	f := newEnvironmentFixture()
	created, _ := f.svc.Create(context.Background(), domain.CreateEnvironmentCommand{UserId: 3, ProjectId: 2, Name: "Production"})
	command := domain.SetEnvironmentProtectionCommand{UserId: 3, ProjectId: 2, EnvironmentId: created.Id, Protected: true}

	environment, changed, err := f.svc.SetProtection(context.Background(), command)
	if err != nil || !changed || !environment.Protected || environment.Version != created.Version {
		t.Fatalf("SetProtection = %+v, %v, %v, want protected at the same version", environment, changed, err)
	}
	if _, changed, err = f.svc.SetProtection(context.Background(), command); err != nil || changed {
		t.Fatalf("SetProtection again = %v, %v, want no change", changed, err)
	}
	command.EnvironmentId = 99
	if _, _, err = f.svc.SetProtection(context.Background(), command); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown environment err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestDeleteEnvironment_Protected(t *testing.T) {
	f := newEnvironmentFixture()
	created, _ := f.svc.Create(context.Background(), domain.CreateEnvironmentCommand{UserId: 3, ProjectId: 2, Name: "Production"})
	if _, _, err := f.svc.SetProtection(context.Background(), domain.SetEnvironmentProtectionCommand{UserId: 3, ProjectId: 2, EnvironmentId: created.Id, Protected: true}); err != nil {
		t.Fatalf("SetProtection: %v", err)
	}

	_, err := f.svc.Delete(context.Background(), domain.DeleteEnvironmentCommand{UserId: 3, ProjectId: 2, EnvironmentId: created.Id})
	if !errors.Is(err, domain.ErrEnvironmentProtected) || f.environments.environments[created.Id].IsDeleted || len(f.flags.deletedEnvironments) != 0 || len(f.changeRequests.deletedEnvironments) != 0 {
		t.Fatalf("Delete err = %v, environment = %+v, want it refused and nothing deleted", err, f.environments.environments[created.Id])
	}

	if _, _, err := f.svc.SetProtection(context.Background(), domain.SetEnvironmentProtectionCommand{UserId: 3, ProjectId: 2, EnvironmentId: created.Id}); err != nil {
		t.Fatalf("SetProtection off: %v", err)
	}
	if _, err := f.svc.Delete(context.Background(), domain.DeleteEnvironmentCommand{UserId: 3, ProjectId: 2, EnvironmentId: created.Id}); err != nil {
		t.Fatalf("Delete after turning protection off: %v", err)
	}
	if !slices.Equal(f.changeRequests.deletedEnvironments, []uint64{created.Id}) {
		t.Fatalf("deleted requests of environments %v, want [%d]", f.changeRequests.deletedEnvironments, created.Id)
	}
}
