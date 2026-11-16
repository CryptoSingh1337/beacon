package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestChangeRequestRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	approver := createUser(t, pool, "bob@example.com")
	project := newProject(t, pool, user.Id, "Checkout")
	other := newProject(t, pool, user.Id, "Search")
	environments := NewEnvironmentRepository(pool)
	production, err := environments.Create(ctx, domain.Environment{ProjectId: project.Id, Key: "production", Name: "Production", CreatedBy: user.Id, CreatedAt: time.Now()})
	if err != nil {
		t.Fatalf("Create production: %v", err)
	}
	staging, err := environments.Create(ctx, domain.Environment{ProjectId: project.Id, Key: "staging", Name: "Staging", CreatedBy: user.Id, CreatedAt: time.Now()})
	if err != nil {
		t.Fatalf("Create staging: %v", err)
	}
	requests := NewChangeRequestRepository(pool)
	at := time.Now().UTC().Truncate(time.Microsecond)
	startsAt := time.Date(2026, 11, 9, 14, 30, 0, 0, time.FixedZone("IST", 5*60*60+30*60))
	change := domain.ChangeRequestChange{
		Schema:      domain.ChangeRequestSchema,
		FlagId:      7,
		Version:     3,
		Name:        "Dark mode",
		Description: new("Dark theme"),
		Tags:        []string{},
		Enabled:     new(true),
		Rules:       []domain.FlagRule{{Id: "r1", Expression: new("Rider.age > 20"), Value: "true"}},
		Rollout: &domain.FlagRollout{Type: domain.GRADUAL, StartsAt: &startsAt, Config: domain.RolloutConfig{
			Schema: domain.RolloutConfigSchema, Attribute: "Rider.id", Steps: []domain.RolloutStep{{AfterMinutes: 0, Percentage: 10}},
		}},
		StartsAt: &startsAt,
		Flags:    []domain.ChangeRequestFlag{{Key: "dark", Version: 2, TargetVersion: new(uint64(1)), Tags: []string{"web"}, Temporary: true}},
		Before:   &domain.FlagPatch{Enabled: new(false), Tags: []string{"web"}},
		Segments: []domain.ChangeRequestSegment{{Id: 3, Key: "beta-riders", Version: 2}},
	}
	request := func(projectId uint64, environmentId *uint64, targetName string) domain.ChangeRequest {
		return domain.ChangeRequest{
			ProjectId:     projectId,
			EnvironmentId: environmentId,
			Type:          domain.ChangeRequestFlagUpdate,
			Status:        domain.ChangeRequestPending,
			TargetName:    targetName,
			Change:        change,
			CreatedBy:     user.Id,
			CreatedAt:     at,
		}
	}

	created, err := requests.Create(ctx, request(project.Id, &production.Id, "dark"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Id == 0 || *created.EnvironmentId != production.Id || created.Status != domain.ChangeRequestPending || created.TargetName != "dark" || !created.CreatedAt.Equal(at) {
		t.Fatalf("created = %+v", created)
	}

	found, err := requests.FindById(ctx, project.Id, created.Id)
	if err != nil {
		t.Fatalf("FindById: %v", err)
	}
	if found.Author.UserId != user.Id || found.Author.Email != "alice@example.com" || found.Resolver != nil {
		t.Fatalf("found = %+v, want Alice as the author and no resolver", found)
	}
	wantChange := change
	utcStart := startsAt.UTC()
	wantChange.StartsAt = &utcStart
	rollout := *change.Rollout
	rollout.StartsAt = &utcStart
	wantChange.Rollout = &rollout
	gotJson, _ := json.Marshal(found.Change)
	wantJson, _ := json.Marshal(wantChange)
	var got, want any
	if err := json.Unmarshal(gotJson, &got); err != nil {
		t.Fatalf("decoding the stored change: %v", err)
	}
	if err := json.Unmarshal(wantJson, &want); err != nil {
		t.Fatalf("decoding the wanted change: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("change = %s, want %s", gotJson, wantJson)
	}
	if found.Change.StartsAt.Location() != time.UTC || found.Change.Rollout.StartsAt.Location() != time.UTC {
		t.Fatalf("starts_at = %v and %v, want UTC", found.Change.StartsAt, found.Change.Rollout.StartsAt)
	}
	if found.Change.Tags == nil || found.Change.Description == nil || found.Change.Before.Temporary != nil {
		t.Fatalf("change = %+v, want an empty tag list kept and absent fields left nil", found.Change)
	}

	if _, err := requests.FindById(ctx, other.Id, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById in another project err = %v, want %v", err, domain.ErrNotFound)
	}

	segmentRequest, err := requests.Create(ctx, request(project.Id, nil, "beta-riders"))
	if err != nil {
		t.Fatalf("Create segment request: %v", err)
	}
	stagingRequest, err := requests.Create(ctx, request(project.Id, &staging.Id, "light"))
	if err != nil {
		t.Fatalf("Create staging request: %v", err)
	}
	if _, err := requests.Create(ctx, request(other.Id, nil, "elsewhere")); err != nil {
		t.Fatalf("Create in another project: %v", err)
	}

	page := func(filter domain.ChangeRequestFilter, pageRequest domain.PageRequest) []uint64 {
		t.Helper()
		found, err := requests.FindPageByProject(ctx, project.Id, filter, pageRequest)
		if err != nil {
			t.Fatalf("FindPageByProject: %v", err)
		}
		ids := []uint64{}
		for _, item := range found.Items {
			ids = append(ids, item.Id)
		}
		return ids
	}
	both := []uint64{production.Id, staging.Id}
	all := domain.PageRequest{Limit: 10}
	if ids := page(domain.ChangeRequestFilter{ReadableEnvironmentIds: both}, all); !reflect.DeepEqual(ids, []uint64{stagingRequest.Id, segmentRequest.Id, created.Id}) {
		t.Fatalf("all = %v, want newest first, this project only", ids)
	}
	if ids := page(domain.ChangeRequestFilter{ReadableEnvironmentIds: []uint64{production.Id}}, all); !reflect.DeepEqual(ids, []uint64{segmentRequest.Id, created.Id}) {
		t.Fatalf("readable production only = %v, want the segment and production requests", ids)
	}
	if ids := page(domain.ChangeRequestFilter{ReadableEnvironmentIds: []uint64{}}, all); !reflect.DeepEqual(ids, []uint64{segmentRequest.Id}) {
		t.Fatalf("nothing readable = %v, want only the segment request", ids)
	}
	if ids := page(domain.ChangeRequestFilter{ReadableEnvironmentIds: both, EnvironmentId: &staging.Id}, all); !reflect.DeepEqual(ids, []uint64{stagingRequest.Id}) {
		t.Fatalf("in staging = %v, want the staging request", ids)
	}
	first, err := requests.FindPageByProject(ctx, project.Id, domain.ChangeRequestFilter{ReadableEnvironmentIds: both}, domain.PageRequest{Limit: 1})
	if err != nil || len(first.Items) != 1 || first.Items[0].Id != stagingRequest.Id || first.NextCursor == nil {
		t.Fatalf("first page = %+v, %v, want the newest and a cursor", first, err)
	}
	if ids := page(domain.ChangeRequestFilter{ReadableEnvironmentIds: both}, domain.PageRequest{Cursor: *first.NextCursor, Limit: 10}); !reflect.DeepEqual(ids, []uint64{segmentRequest.Id, created.Id}) {
		t.Fatalf("next page = %v, want the older two", ids)
	}

	if err := requests.SetStatus(ctx, project.Id, created.Id, domain.ChangeRequestApplied, approver.Id); err != nil {
		t.Fatalf("SetStatus: %v", err)
	}
	resolved, err := requests.FindById(ctx, project.Id, created.Id)
	if err != nil || resolved.Status != domain.ChangeRequestApplied || *resolved.UpdatedBy != approver.Id || resolved.UpdatedAt == nil {
		t.Fatalf("resolved = %+v, %v, want applied by Bob", resolved, err)
	}
	if resolved.Resolver == nil || resolved.Resolver.UserId != approver.Id || resolved.Resolver.Email != "bob@example.com" || resolved.Author.UserId != user.Id {
		t.Fatalf("resolved = %+v, want Alice as the author and Bob as the resolver", resolved)
	}
	if ids := page(domain.ChangeRequestFilter{ReadableEnvironmentIds: both, Status: domain.ChangeRequestApplied}, all); !reflect.DeepEqual(ids, []uint64{created.Id}) {
		t.Fatalf("applied = %v, want the applied request", ids)
	}
	if ids := page(domain.ChangeRequestFilter{ReadableEnvironmentIds: both, Status: domain.ChangeRequestPending}, all); !reflect.DeepEqual(ids, []uint64{stagingRequest.Id, segmentRequest.Id}) {
		t.Fatalf("pending = %v, want the other two", ids)
	}

	closed, err := requests.Create(ctx, request(project.Id, &production.Id, "dark"))
	if err != nil {
		t.Fatalf("Create the request to close: %v", err)
	}
	if err := requests.SetStatus(ctx, project.Id, closed.Id, domain.ChangeRequestClosed, user.Id); err != nil {
		t.Fatalf("SetStatus closed: %v", err)
	}
	waiting, err := requests.Create(ctx, request(project.Id, &production.Id, "light"))
	if err != nil {
		t.Fatalf("Create the waiting request: %v", err)
	}
	pending := func(environmentId *uint64) []uint64 {
		t.Helper()
		found, err := requests.FindPending(ctx, project.Id, environmentId)
		if err != nil {
			t.Fatalf("FindPending: %v", err)
		}
		ids := []uint64{}
		for _, item := range found {
			ids = append(ids, item.Id)
		}
		return ids
	}
	if ids := pending(&production.Id); !reflect.DeepEqual(ids, []uint64{waiting.Id}) {
		t.Fatalf("pending in production = %v, want only the waiting request, not the applied or closed one", ids)
	}
	if ids := pending(&staging.Id); !reflect.DeepEqual(ids, []uint64{stagingRequest.Id}) {
		t.Fatalf("pending in staging = %v, want the staging request", ids)
	}
	if ids := pending(nil); !reflect.DeepEqual(ids, []uint64{segmentRequest.Id}) {
		t.Fatalf("pending segment requests = %v, want this project's segment request", ids)
	}

	if err := requests.DeleteByEnvironment(ctx, other.Id, staging.Id, user.Id); err != nil {
		t.Fatalf("DeleteByEnvironment in another project: %v", err)
	}
	if _, err := requests.FindById(ctx, project.Id, stagingRequest.Id); err != nil {
		t.Fatalf("FindById after a delete in another project: %v, want the request kept", err)
	}
	if err := requests.DeleteByEnvironment(ctx, project.Id, staging.Id, user.Id); err != nil {
		t.Fatalf("DeleteByEnvironment: %v", err)
	}
	if _, err := requests.FindById(ctx, project.Id, stagingRequest.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted with its environment err = %v, want %v", err, domain.ErrNotFound)
	}
	if ids := pending(&staging.Id); len(ids) != 0 {
		t.Fatalf("pending in staging after its deletion = %v, want none", ids)
	}
	if err := requests.DeleteByProjects(ctx, []uint64{project.Id}, user.Id); err != nil {
		t.Fatalf("DeleteByProject: %v", err)
	}
	if ids := page(domain.ChangeRequestFilter{ReadableEnvironmentIds: both}, all); len(ids) != 0 {
		t.Fatalf("after DeleteByProject = %v, want none", ids)
	}
	remaining, err := requests.FindPageByProject(ctx, other.Id, domain.ChangeRequestFilter{ReadableEnvironmentIds: []uint64{}}, all)
	if err != nil || len(remaining.Items) != 1 {
		t.Fatalf("other project = %+v, %v, want its request kept", remaining, err)
	}
}

func TestEnvironmentRepository_Protection(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	project := newProject(t, pool, user.Id, "Checkout")
	other := newProject(t, pool, user.Id, "Search")
	environments := NewEnvironmentRepository(pool)
	created, err := environments.Create(ctx, domain.Environment{ProjectId: project.Id, Key: "production", Name: "Production", CreatedBy: user.Id, CreatedAt: time.Now()})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Protected {
		t.Fatalf("created = %+v, want it unprotected", created)
	}
	if locked, err := environments.FindById(ctx, project.Id, created.Id); err != nil || locked.Id != created.Id {
		t.Fatalf("FindById = %+v, %v, want the environment", locked, err)
	}
	if _, err := environments.FindById(ctx, other.Id, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById in another project err = %v, want %v", err, domain.ErrNotFound)
	}

	protected, err := environments.SetProtected(ctx, project.Id, created.Id, true, user.Id)
	if err != nil || !protected.Protected || protected.Version != created.Version || *protected.UpdatedBy != user.Id {
		t.Fatalf("SetProtected = %+v, %v, want protected at the same version", protected, err)
	}
	if _, err := environments.SetProtected(ctx, other.Id, created.Id, true, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("SetProtected in another project err = %v, want %v", err, domain.ErrNotFound)
	}

	if _, err := environments.Delete(ctx, project.Id, created.Id, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete while protected err = %v, want %v", err, domain.ErrNotFound)
	}
	found, err := environments.FindById(ctx, project.Id, created.Id)
	if err != nil || !found.Protected {
		t.Fatalf("FindById = %+v, %v, want it kept and still protected", found, err)
	}

	target, err := NewAccessRepository(pool).FindProjectTarget(ctx, project.Key, created.Id, "")
	if err != nil || target.Environment == nil || !target.Environment.Protected {
		t.Fatalf("target = %+v, %v, want the protected environment", target, err)
	}

	if _, err := environments.SetProtected(ctx, project.Id, created.Id, false, user.Id); err != nil {
		t.Fatalf("SetProtected off: %v", err)
	}
	if _, err := environments.Delete(ctx, project.Id, created.Id, user.Id); err != nil {
		t.Fatalf("Delete after turning protection off: %v", err)
	}
	if _, err := environments.FindById(ctx, project.Id, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestChangeRequestChange_KeepsAZeroStartsAt(t *testing.T) {
	zero := time.Time{}
	encoded, err := json.Marshal(toChangeRequestChangeEntity(domain.ChangeRequestChange{StartsAt: &zero, EndsAt: &zero}))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var decoded ChangeRequestChangeEntity
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	change := toChangeRequestChangeDomain(decoded)
	if change.StartsAt == nil || !change.StartsAt.IsZero() || change.EndsAt == nil || !change.EndsAt.IsZero() {
		t.Fatalf("starts_at = %v, ends_at = %v from %s, want both kept as the zero time", change.StartsAt, change.EndsAt, encoded)
	}
}
