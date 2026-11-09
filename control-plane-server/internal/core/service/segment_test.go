package service

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeSegments struct {
	segments        map[uint64]domain.Segment
	nextId          uint64
	shared          []string
	locked          []uint64
	searched        []uint64
	deletedProjects []uint64
}

func segmentsOf(segments ...domain.Segment) *fakeSegments {
	f := &fakeSegments{segments: map[uint64]domain.Segment{}}
	for _, segment := range segments {
		f.segments[segment.Id] = segment
		f.nextId = max(f.nextId, segment.Id)
	}
	return f
}

func (f *fakeSegments) Create(_ context.Context, segment domain.Segment) (domain.Segment, error) {
	for _, stored := range f.segments {
		if !stored.IsDeleted && stored.ProjectId == segment.ProjectId && stored.Key == segment.Key {
			return domain.Segment{}, domain.ErrSegmentKeyTaken
		}
	}
	f.nextId++
	segment.Id = f.nextId
	f.segments[segment.Id] = segment
	return segment, nil
}

func (f *fakeSegments) FindPageByProject(_ context.Context, projectId uint64, _ domain.PageRequest) (domain.Page[domain.Segment], error) {
	page := domain.Page[domain.Segment]{Items: []domain.Segment{}}
	for id := uint64(1); id <= f.nextId; id++ {
		if stored, ok := f.segments[id]; ok && !stored.IsDeleted && stored.ProjectId == projectId {
			page.Items = append(page.Items, stored)
		}
	}
	return page, nil
}

func (f *fakeSegments) FindByAttributeText(_ context.Context, projectId uint64, text string, page domain.PageRequest) (domain.Page[domain.Segment], error) {
	f.searched = append(f.searched, projectId)
	result := domain.Page[domain.Segment]{Items: []domain.Segment{}}
	for id := page.Cursor + 1; id <= f.nextId; id++ {
		stored, ok := f.segments[id]
		if !ok || stored.IsDeleted || stored.ProjectId != projectId || !strings.Contains(stored.Expression, text) {
			continue
		}
		if len(result.Items) == page.Limit {
			cursor := result.Items[page.Limit-1].Id
			result.NextCursor = &cursor
			break
		}
		result.Items = append(result.Items, stored)
	}
	return result, nil
}

func (f *fakeSegments) FindById(_ context.Context, projectId uint64, id uint64) (domain.Segment, error) {
	stored, ok := f.segments[id]
	if !ok || stored.IsDeleted || stored.ProjectId != projectId {
		return domain.Segment{}, domain.ErrNotFound
	}
	return stored, nil
}

func (f *fakeSegments) FindByKeys(_ context.Context, projectId uint64, keys []string) ([]domain.Segment, error) {
	segments := []domain.Segment{}
	for id := uint64(1); id <= f.nextId; id++ {
		if stored, ok := f.segments[id]; ok && !stored.IsDeleted && stored.ProjectId == projectId && slices.Contains(keys, stored.Key) {
			segments = append(segments, stored)
		}
	}
	return segments, nil
}

func (f *fakeSegments) FindByKeysForShare(ctx context.Context, projectId uint64, keys []string) ([]domain.Segment, error) {
	f.shared = append(f.shared, keys...)
	return f.FindByKeys(ctx, projectId, keys)
}

func (f *fakeSegments) LockById(ctx context.Context, projectId uint64, id uint64) (domain.Segment, error) {
	f.locked = append(f.locked, id)
	return f.FindById(ctx, projectId, id)
}

func (f *fakeSegments) Update(ctx context.Context, segment domain.Segment) (domain.Segment, error) {
	stored, err := f.FindById(ctx, segment.ProjectId, segment.Id)
	if err != nil || stored.Version != segment.Version {
		return domain.Segment{}, domain.ErrNotFound
	}
	stored.Name, stored.Description, stored.Expression, stored.UpdatedBy = segment.Name, segment.Description, segment.Expression, segment.UpdatedBy
	stored.Version++
	f.segments[stored.Id] = stored
	return stored, nil
}

func (f *fakeSegments) Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.Segment, error) {
	stored, err := f.FindById(ctx, projectId, id)
	if err != nil {
		return domain.Segment{}, err
	}
	stored.IsDeleted, stored.UpdatedBy = true, &deletedBy
	f.segments[id] = stored
	return stored, nil
}

func (f *fakeSegments) DeleteByProject(_ context.Context, projectId uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectId)
	return nil
}

type segmentFixture struct {
	svc          *SegmentDomainService
	segments     *fakeSegments
	environments *fakeEnvironments
	flags        *fakeFlags
	engine       *fakeEngine
}

func newSegmentFixture() segmentFixture {
	f := segmentFixture{
		segments: segmentsOf(),
		environments: &fakeEnvironments{environments: map[uint64]domain.Environment{
			1: {Id: 1, ProjectId: 5, Key: "staging"},
			2: {Id: 2, ProjectId: 5, Key: "production"},
		}},
		flags:  &fakeFlags{flags: map[uint64]domain.Flag{}},
		engine: &fakeEngine{},
	}
	f.svc = NewSegmentDomainService(f.segments, f.environments, f.flags, f.engine)
	f.svc.now = func() time.Time { return now }
	return f
}

func (f segmentFixture) create(t *testing.T, key string) domain.Segment {
	t.Helper()
	segment, err := f.svc.Create(context.Background(), domain.CreateSegmentCommand{UserId: 3, ProjectId: 5, Key: key, Name: "Beta riders", Expression: `Rider.beta == true`})
	if err != nil {
		t.Fatalf("Create %s: %v", key, err)
	}
	return segment
}

func TestSegments(t *testing.T) {
	f := newSegmentFixture()
	ctx := context.Background()
	description := "Riders in the beta"
	created, err := f.svc.Create(ctx, domain.CreateSegmentCommand{UserId: 3, ProjectId: 5, Key: "beta-riders", Name: " Beta riders ", Description: &description, Expression: "  Rider.beta == true  "})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	want := domain.Segment{Id: 1, ProjectId: 5, Key: "beta-riders", Name: "Beta riders", Description: &description, Expression: "Rider.beta == true", Version: 1, CreatedBy: 3, CreatedAt: now}
	if !reflect.DeepEqual(created, want) {
		t.Fatalf("created = %+v, want %+v", created, want)
	}
	if _, err := f.svc.Create(ctx, domain.CreateSegmentCommand{UserId: 3, ProjectId: 5, Key: "beta-riders", Name: "Again", Expression: `Rider.beta == true`}); !errors.Is(err, domain.ErrSegmentKeyTaken) {
		t.Fatalf("repeated key err = %v, want %v", err, domain.ErrSegmentKeyTaken)
	}

	updated, err := f.svc.Update(ctx, domain.UpdateSegmentCommand{UserId: 4, ProjectId: 5, SegmentId: created.Id, Version: 1, Name: "Beta", Expression: `Rider.beta == true and Rider.age > 18`})
	if err != nil || updated.Version != 2 || updated.Name != "Beta" || updated.Key != "beta-riders" || updated.Description != nil || *updated.UpdatedBy != 4 {
		t.Fatalf("Update = %+v, %v, want version 2 named Beta without a description", updated, err)
	}
	if _, err := f.svc.Update(ctx, domain.UpdateSegmentCommand{UserId: 4, ProjectId: 5, SegmentId: created.Id, Version: 1, Name: "Beta", Expression: `Rider.beta == true`}); !errors.Is(err, domain.ErrSegmentChanged) {
		t.Fatalf("stale Update err = %v, want %v", err, domain.ErrSegmentChanged)
	}
	if _, err := f.svc.Update(ctx, domain.UpdateSegmentCommand{UserId: 4, ProjectId: 6, SegmentId: created.Id, Version: 2, Name: "Beta", Expression: `Rider.beta == true`}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update in another project err = %v, want %v", err, domain.ErrNotFound)
	}

	page, err := f.svc.List(ctx, domain.ListSegmentsQuery{ProjectId: 5, Page: domain.PageRequest{Limit: 50}})
	if err != nil || len(page.Items) != 1 || page.Items[0].Version != 2 {
		t.Fatalf("List = %+v, %v, want the updated segment", page, err)
	}
}

func TestSegments_Rejected(t *testing.T) {
	f := newSegmentFixture()
	ctx := context.Background()
	f.create(t, "taken")
	tests := []struct {
		name        string
		key         string
		segmentName string
		expression  string
		want        error
		wantText    string
	}{
		{"invalid key", "Beta Riders", "", `Rider.beta == true`, domain.ErrInvalidInput, "key must use only"},
		{"long key", strings.Repeat("a", maxKeyLength+1), "", `Rider.beta == true`, domain.ErrInvalidInput, "key must use only"},
		{"blank name", "beta", " ", `Rider.beta == true`, domain.ErrInvalidInput, "name"},
		{"blank expression", "beta", "Beta", "   ", domain.ErrInvalidInput, "expression is required"},
		{"syntax error", "beta", "Beta", `Rider.age >`, domain.ErrInvalidRule, ""},
		{"segment reference", "beta", "Beta", `in segment "taken" and Rider.age > 20`, domain.ErrInvalidInput, "a segment can't refer to another segment"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := f.svc.Create(ctx, domain.CreateSegmentCommand{UserId: 3, ProjectId: 5, Key: tt.key, Name: tt.segmentName, Expression: tt.expression})
			if !errors.Is(err, tt.want) || !strings.Contains(err.Error(), tt.wantText) {
				t.Fatalf("Create err = %v, want %v containing %q", err, tt.want, tt.wantText)
			}
			_, err = f.svc.Update(ctx, domain.UpdateSegmentCommand{UserId: 3, ProjectId: 5, SegmentId: 1, Version: 1, Name: tt.segmentName, Expression: tt.expression})
			if tt.key == "beta" && (!errors.Is(err, tt.want) || !strings.Contains(err.Error(), tt.wantText)) {
				t.Fatalf("Update err = %v, want %v containing %q", err, tt.want, tt.wantText)
			}
		})
	}
}

func TestDeleteSegment(t *testing.T) {
	uses, near, other, broken := `in segment "beta-riders" and Rider.age > 20`, `in segment "beta-riders-2"`, `Rider.plan == "beta-riders"`, `in segment "beta-riders" >`
	tests := []struct {
		name  string
		flags map[uint64]domain.Flag
		want  error
	}{
		{"unused", map[uint64]domain.Flag{}, nil},
		{"used by a flag", map[uint64]domain.Flag{1: {Id: 1, EnvironmentId: 2, Rules: []domain.FlagRule{{Expression: nil}, {Expression: &uses}}}}, domain.ErrSegmentInUse},
		{"used by an archived flag", map[uint64]domain.Flag{1: {Id: 1, EnvironmentId: 1, ArchivedAt: new(now), Rules: []domain.FlagRule{{Expression: &uses}}}}, domain.ErrSegmentInUse},
		{"used by a deleted flag", map[uint64]domain.Flag{1: {Id: 1, EnvironmentId: 1, IsDeleted: true, Rules: []domain.FlagRule{{Expression: &uses}}}}, nil},
		{"used by a flag in another project", map[uint64]domain.Flag{1: {Id: 1, EnvironmentId: 9, Rules: []domain.FlagRule{{Expression: &uses}}}}, nil},
		{"near misses", map[uint64]domain.Flag{
			1: {Id: 1, EnvironmentId: 1, Rules: []domain.FlagRule{{Expression: &near}}},
			2: {Id: 2, EnvironmentId: 1, Rules: []domain.FlagRule{{Expression: &other}}},
			3: {Id: 3, EnvironmentId: 1, Rules: []domain.FlagRule{{Expression: &broken}}},
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newSegmentFixture()
			segment := f.create(t, "beta-riders")
			f.flags.flags = tt.flags
			deleted, err := f.svc.Delete(context.Background(), domain.DeleteSegmentCommand{UserId: 4, ProjectId: 5, SegmentId: segment.Id})
			if !errors.Is(err, tt.want) {
				t.Fatalf("Delete err = %v, want %v", err, tt.want)
			}
			if !slices.Equal(f.segments.locked, []uint64{segment.Id}) {
				t.Fatalf("locked %v, want the segment locked first", f.segments.locked)
			}
			if stored := f.segments.segments[segment.Id]; stored.IsDeleted != (tt.want == nil) || (tt.want == nil && deleted.Key != "beta-riders") {
				t.Fatalf("stored = %+v, deleted = %+v, want deleted only when unused", stored, deleted)
			}
		})
	}
}

func TestDeleteSegment_StopsAtTheFirstFlagUsingIt(t *testing.T) {
	f := newSegmentFixture()
	segment := f.create(t, "beta-riders")
	uses := `in segment "beta-riders"`
	f.flags.flags = map[uint64]domain.Flag{
		1: {Id: 1, EnvironmentId: 1, Rules: []domain.FlagRule{{Expression: &uses}}},
		2: {Id: 2, EnvironmentId: 2, Rules: []domain.FlagRule{{Expression: &uses}}},
	}
	f.engine.inspected = nil
	if _, err := f.svc.Delete(context.Background(), domain.DeleteSegmentCommand{UserId: 4, ProjectId: 5, SegmentId: segment.Id}); !errors.Is(err, domain.ErrSegmentInUse) {
		t.Fatalf("Delete err = %v, want %v", err, domain.ErrSegmentInUse)
	}
	if len(f.engine.inspected) != 1 {
		t.Fatalf("inspected %v, want the first flag only", f.engine.inspected)
	}
}

func TestDeleteSegment_PagesThroughCandidates(t *testing.T) {
	f := newSegmentFixture()
	segment := f.create(t, "beta-riders")
	near, uses := `in segment "beta-riders-2"`, `in segment "beta-riders"`
	f.flags.flags = map[uint64]domain.Flag{}
	for id := uint64(1); id <= domain.MaxPageLimit; id++ {
		f.flags.flags[id] = domain.Flag{Id: id, EnvironmentId: 1, Rules: []domain.FlagRule{{Expression: &near}}}
	}
	f.flags.flags[domain.MaxPageLimit+1] = domain.Flag{Id: domain.MaxPageLimit + 1, EnvironmentId: 2, Rules: []domain.FlagRule{{Expression: &uses}}}
	if _, err := f.svc.Delete(context.Background(), domain.DeleteSegmentCommand{UserId: 4, ProjectId: 5, SegmentId: segment.Id}); !errors.Is(err, domain.ErrSegmentInUse) {
		t.Fatalf("Delete err = %v, want %v from the second page", err, domain.ErrSegmentInUse)
	}
	if _, err := f.svc.Delete(context.Background(), domain.DeleteSegmentCommand{UserId: 4, ProjectId: 5, SegmentId: 99}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing segment err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestListSegmentFlags(t *testing.T) {
	f := newSegmentFixture()
	segment := f.create(t, "beta-riders")
	uses, near, broken := `in segment "beta-riders"`, `in segment "beta-riders-2"`, `in segment "beta-riders" >`
	f.flags.flags = map[uint64]domain.Flag{
		1: {Id: 1, EnvironmentId: 1, Key: "checkout", Name: "Checkout", Rules: []domain.FlagRule{{Expression: &broken}, {Expression: nil}, {Expression: &uses}}},
		2: {Id: 2, EnvironmentId: 1, Key: "codes", Name: "Codes", Rules: []domain.FlagRule{{Expression: &near}}},
		3: {Id: 3, EnvironmentId: 2, Key: "checkout", Name: "Checkout", Rules: []domain.FlagRule{{Expression: &uses}}},
	}
	access := domain.Access{ProjectId: 5, ProjectKey: "checkout", Documents: []domain.PolicyDocument{
		viewerDocument(), document(statement(domain.DENY, domain.EnvironmentRead, "project/checkout/environment/production")),
	}}

	got, err := f.svc.ListFlags(context.Background(), domain.ListSegmentFlagsQuery{Access: access, SegmentId: segment.Id, Page: domain.PageRequest{Limit: 50}})
	if err != nil {
		t.Fatalf("ListFlags: %v", err)
	}
	want := []domain.FlagRef{{Id: 1, Key: "checkout", Name: "Checkout", EnvironmentId: 1, EnvironmentKey: "staging"}}
	if !reflect.DeepEqual(got.Items, want) || got.NextCursor != nil || !slices.Equal(f.flags.searched, []uint64{1}) {
		t.Fatalf("ListFlags = %+v searching %v, want %+v from staging only", got, f.flags.searched, want)
	}

	got, err = f.svc.ListFlags(context.Background(), domain.ListSegmentFlagsQuery{Access: access, SegmentId: segment.Id, Page: domain.PageRequest{Cursor: 1, Limit: 1}})
	if err != nil || len(got.Items) != 0 || got.NextCursor != nil {
		t.Fatalf("second page = %+v, %v, want flag 2 dropped and no cursor", got, err)
	}

	f.flags.searched = nil
	denied := domain.Access{ProjectId: 5, ProjectKey: "checkout", Documents: []domain.PolicyDocument{document(statement(domain.ALLOW, domain.ProjectRead, "project/checkout"))}}
	got, err = f.svc.ListFlags(context.Background(), domain.ListSegmentFlagsQuery{Access: denied, SegmentId: segment.Id, Page: domain.PageRequest{Limit: 50}})
	if err != nil || len(got.Items) != 0 || got.NextCursor != nil || f.flags.searched != nil {
		t.Fatalf("ListFlags = %+v, %v, searched %v, want an empty page without a search", got, err, f.flags.searched)
	}

	if _, err := f.svc.ListFlags(context.Background(), domain.ListSegmentFlagsQuery{Access: access, SegmentId: 99, Page: domain.PageRequest{Limit: 50}}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing segment err = %v, want %v", err, domain.ErrNotFound)
	}
}
