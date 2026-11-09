package service

import (
	"context"
	"encoding/base64"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeProjects struct {
	projects map[uint64]domain.Project
	nextId   uint64
	locked   []uint64
}

func (f *fakeProjects) Create(_ context.Context, project domain.Project) (domain.Project, error) {
	f.nextId++
	project.Id = f.nextId
	f.projects[project.Id] = project
	return project, nil
}

func (f *fakeProjects) FindById(_ context.Context, id uint64) (domain.Project, error) {
	project, ok := f.projects[id]
	if !ok || project.IsDeleted {
		return domain.Project{}, domain.ErrNotFound
	}
	return project, nil
}

func (f *fakeProjects) FindByKey(_ context.Context, key string) (domain.Project, error) {
	for _, project := range f.projects {
		if project.Key == key && !project.IsDeleted {
			return project, nil
		}
	}
	return domain.Project{}, domain.ErrNotFound
}

func (f *fakeProjects) FindByIds(_ context.Context, ids []uint64) ([]domain.Project, error) {
	projects := []domain.Project{}
	for _, id := range slices.Sorted(maps.Keys(f.projects)) {
		if project := f.projects[id]; slices.Contains(ids, id) && !project.IsDeleted {
			projects = append(projects, project)
		}
	}
	return projects, nil
}

func (f *fakeProjects) FindByOrganization(_ context.Context, organizationId uint64) ([]domain.Project, error) {
	projects := []domain.Project{}
	for _, id := range slices.Sorted(maps.Keys(f.projects)) {
		if project := f.projects[id]; project.OrganizationId == organizationId && !project.IsDeleted {
			projects = append(projects, project)
		}
	}
	return projects, nil
}

func (f *fakeProjects) LockById(ctx context.Context, id uint64) (domain.Project, error) {
	f.locked = append(f.locked, id)
	return f.FindById(ctx, id)
}

func (f *fakeProjects) Update(ctx context.Context, project domain.Project) (domain.Project, error) {
	stored, err := f.FindById(ctx, project.Id)
	if err != nil {
		return domain.Project{}, err
	}
	stored.Name, stored.Description, stored.UpdatedBy = project.Name, project.Description, project.UpdatedBy
	f.projects[project.Id] = stored
	return stored, nil
}

func (f *fakeProjects) Delete(ctx context.Context, id uint64, deletedBy uint64) (domain.Project, error) {
	stored, err := f.FindById(ctx, id)
	if err != nil {
		return domain.Project{}, err
	}
	stored.IsDeleted, stored.UpdatedBy = true, &deletedBy
	f.projects[id] = stored
	return stored, nil
}

const (
	ownerRoleId  uint64 = 7
	editorRoleId uint64 = 8
	viewerRoleId uint64 = 9
)

type fakeRoles struct {
	roles           []domain.Role
	policies        map[uint64][]uint64
	inUse           map[uint64]bool
	inUseAt         time.Time
	locked          []uint64
	deleted         []uint64
	deletedProjects []uint64
}

func builtInRoles() *fakeRoles {
	return &fakeRoles{
		roles: []domain.Role{
			{Id: ownerRoleId, Name: domain.OwnerRole},
			{Id: editorRoleId, Name: domain.EditorRole},
			{Id: viewerRoleId, Name: domain.ViewerRole},
		},
		policies: map[uint64][]uint64{},
		inUse:    map[uint64]bool{},
	}
}

func (f *fakeRoles) visible(role domain.Role, projectId uint64) bool {
	return !role.IsDeleted && (role.ProjectId == nil || *role.ProjectId == projectId)
}

func (f *fakeRoles) withPolicies(role domain.Role) domain.RoleWithPolicies {
	policies := []domain.PolicyRef{}
	for _, id := range f.policies[role.Id] {
		policies = append(policies, domain.PolicyRef{Id: id})
	}
	return domain.RoleWithPolicies{Id: role.Id, ProjectId: role.ProjectId, Name: role.Name, Description: role.Description, Policies: policies, Version: role.Version}
}

func (f *fakeRoles) FindByProject(_ context.Context, projectId uint64, _ domain.PageRequest) (domain.Page[domain.RoleWithPolicies], error) {
	var roles []domain.RoleWithPolicies
	for _, role := range f.roles {
		if f.visible(role, projectId) {
			roles = append(roles, f.withPolicies(role))
		}
	}
	return domain.Page[domain.RoleWithPolicies]{Items: roles}, nil
}

func (f *fakeRoles) FindById(_ context.Context, projectId uint64, id uint64) (domain.RoleWithPolicies, error) {
	for _, role := range f.roles {
		if role.Id == id && f.visible(role, projectId) {
			return f.withPolicies(role), nil
		}
	}
	return domain.RoleWithPolicies{}, domain.ErrNotFound
}

func (f *fakeRoles) FindByName(_ context.Context, projectId uint64, name string) (domain.Role, error) {
	for _, role := range f.roles {
		if strings.EqualFold(role.Name, name) && f.visible(role, projectId) {
			return role, nil
		}
	}
	return domain.Role{}, domain.ErrNotFound
}

func (f *fakeRoles) FindByIdsForShare(_ context.Context, projectId uint64, ids []uint64) ([]domain.Role, error) {
	var roles []domain.Role
	for _, role := range f.roles {
		if slices.Contains(ids, role.Id) && f.visible(role, projectId) {
			roles = append(roles, role)
		}
	}
	return roles, nil
}

func (f *fakeRoles) LockById(_ context.Context, projectId uint64, id uint64) (domain.Role, error) {
	for _, role := range f.roles {
		if role.Id == id && f.visible(role, projectId) {
			f.locked = append(f.locked, id)
			return role, nil
		}
	}
	return domain.Role{}, domain.ErrNotFound
}

func (f *fakeRoles) IsInUse(_ context.Context, id uint64, now time.Time) (bool, error) {
	f.inUseAt = now
	return f.inUse[id], nil
}

func (f *fakeRoles) Create(_ context.Context, role domain.Role) (domain.Role, error) {
	role.Id = uint64(100 + len(f.roles))
	f.roles = append(f.roles, role)
	return role, nil
}

func (f *fakeRoles) Update(_ context.Context, role domain.Role) (domain.Role, error) {
	for i, stored := range f.roles {
		if stored.Id == role.Id && !stored.IsDeleted && stored.ProjectId != nil && *stored.ProjectId == *role.ProjectId && stored.Version == role.Version {
			f.roles[i].Name, f.roles[i].Description, f.roles[i].UpdatedBy, f.roles[i].Version = role.Name, role.Description, role.UpdatedBy, role.Version+1
			return f.roles[i], nil
		}
	}
	return domain.Role{}, domain.ErrNotFound
}

func (f *fakeRoles) SetPolicies(_ context.Context, roleId uint64, policyIds []uint64, _ uint64, _ time.Time) error {
	f.policies[roleId] = slices.Clone(policyIds)
	return nil
}

func (f *fakeRoles) Delete(_ context.Context, id uint64, _ uint64) error {
	f.deleted = append(f.deleted, id)
	for i, role := range f.roles {
		if role.Id == id {
			f.roles[i].IsDeleted = true
		}
	}
	return nil
}

func (f *fakeRoles) DeleteByProject(_ context.Context, projectId uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectId)
	return nil
}

type projectFixture struct {
	svc            *ProjectDomainService
	projects       *fakeProjects
	environments   *fakeEnvironments
	flags          *fakeFlags
	roles          *fakeRoles
	policies       *fakePolicies
	access         *fakeAccess
	invitations    *fakeInvitations
	apiKeys        *fakeApiKeys
	attributes     *fakeContextAttributes
	strategies     *fakeRolloutStrategies
	segments       *fakeSegments
	changeRequests *fakeChangeRequests
}

func newProjectFixture(roles *fakeRoles) projectFixture {
	f := projectFixture{
		projects:       &fakeProjects{projects: map[uint64]domain.Project{}},
		environments:   &fakeEnvironments{environments: map[uint64]domain.Environment{}},
		flags:          &fakeFlags{flags: map[uint64]domain.Flag{}},
		roles:          roles,
		policies:       builtInPolicies(),
		access:         &fakeAccess{},
		invitations:    &fakeInvitations{invitations: map[uint64]domain.Invitation{}},
		apiKeys:        &fakeApiKeys{apiKeys: map[uint64]domain.ApiKey{}},
		attributes:     &fakeContextAttributes{attributes: map[uint64]domain.ContextAttribute{}},
		strategies:     &fakeRolloutStrategies{strategies: map[uint64]domain.RolloutStrategy{}},
		segments:       segmentsOf(),
		changeRequests: &fakeChangeRequests{requests: map[uint64]domain.ChangeRequest{}},
	}
	f.svc = NewProjectDomainService(f.projects, f.environments, f.flags, f.roles, f.policies, f.access, f.invitations, f.apiKeys, f.attributes, f.strategies, f.segments, f.changeRequests)
	f.svc.now = func() time.Time { return now }
	return f
}

func TestCreateProject(t *testing.T) {
	f := newProjectFixture(builtInRoles())
	project, err := f.svc.Create(context.Background(), domain.CreateProjectCommand{UserId: 3, OrganizationId: 4, Name: "  Checkout ", Description: new("Payments")})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if project.Id == 0 || project.Name != "Checkout" || *project.Description != "Payments" || project.OrganizationId != 4 || project.CreatedBy != 3 || !project.CreatedAt.Equal(now) {
		t.Fatalf("project = %+v, want the trimmed name created by user 3", project)
	}
	if key, err := base64.RawURLEncoding.DecodeString(project.Key); err != nil || len(key) != 16 {
		t.Fatalf("key = %q, want a 16-byte UUID as unpadded base64url", project.Key)
	}
	member := domain.ProjectMember{Id: 1, ProjectId: project.Id, UserId: 3, CreatedBy: 3, CreatedAt: now}
	if !reflect.DeepEqual(f.access.members, []domain.ProjectMember{member}) {
		t.Fatalf("members = %+v, want [%+v]", f.access.members, member)
	}
	set := roleSet{MemberId: 1, RoleIds: []uint64{ownerRoleId}, SetBy: 3, SetAt: now}
	if !reflect.DeepEqual(f.access.roleSets, []roleSet{set}) {
		t.Fatalf("role sets = %+v, want [%+v]", f.access.roleSets, set)
	}

	other, err := f.svc.Create(context.Background(), domain.CreateProjectCommand{UserId: 3, Name: "Billing"})
	if err != nil || other.Key == project.Key {
		t.Fatalf("second Create = %+v, %v, want a different key than %q", other, err, project.Key)
	}
}

func TestListProjects(t *testing.T) {
	f := newProjectFixture(builtInRoles())
	f.projects.projects = map[uint64]domain.Project{3: {Id: 3, Key: "checkout"}, 4: {Id: 4, Key: "billing"}, 5: {Id: 5, Key: "search"}}
	f.access.accesses = map[uint64]domain.Access{
		3: {ProjectId: 3, ProjectKey: "checkout", Documents: []domain.PolicyDocument{viewerDocument()}},
		4: {ProjectId: 4, ProjectKey: "billing", Documents: []domain.PolicyDocument{viewerDocument(), document(statement(domain.DENY, domain.ProjectRead, "project/billing"))}},
		5: {ProjectId: 5, ProjectKey: "search", Documents: []domain.PolicyDocument{viewerDocument()}},
	}

	got, err := f.svc.List(context.Background(), domain.ListProjectsQuery{UserId: 1, Page: domain.PageRequest{Limit: 2}})
	if err != nil || !reflect.DeepEqual(got.Items, []domain.Project{{Id: 3, Key: "checkout"}}) || got.NextCursor == nil || *got.NextCursor != 4 {
		t.Fatalf("List = %+v, %v, want only checkout and a cursor past billing", got, err)
	}
	got, err = f.svc.List(context.Background(), domain.ListProjectsQuery{UserId: 1, Page: domain.PageRequest{Cursor: 4, Limit: 2}})
	if err != nil || !reflect.DeepEqual(got.Items, []domain.Project{{Id: 5, Key: "search"}}) || got.NextCursor != nil {
		t.Fatalf("List = %+v, %v, want search on the last page", got, err)
	}
}

func TestListOrganizationProjects(t *testing.T) {
	f := newProjectFixture(builtInRoles())
	f.projects.projects = map[uint64]domain.Project{3: {Id: 3, Key: "checkout", OrganizationId: 4}, 4: {Id: 4, Key: "billing", OrganizationId: 6}}
	f.access.accesses = map[uint64]domain.Access{
		3: {ProjectId: 3, ProjectKey: "checkout", Owner: true},
	}

	got, err := f.svc.ListInOrganization(context.Background(), domain.ListOrganizationProjectsQuery{UserId: 1, OrganizationId: 4, Page: domain.PageRequest{Limit: 50}})
	if err != nil || !reflect.DeepEqual(got.Items, []domain.Project{{Id: 3, Key: "checkout", OrganizationId: 4}}) || got.NextCursor != nil {
		t.Fatalf("ListInOrganization = %+v, %v, want only checkout", got, err)
	}
	if f.access.accessArgs != [2]uint64{1, 4} {
		t.Fatalf("access args = %v, want user 1 in organization 4", f.access.accessArgs)
	}
}

func TestCreateProject_Invalid(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"blank name", "  "},
		{"long name", strings.Repeat("x", 256)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newProjectFixture(builtInRoles())
			_, err := f.svc.Create(context.Background(), domain.CreateProjectCommand{UserId: 3, Name: tt.input})
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidInput)
			}
			if len(f.projects.projects) != 0 || len(f.access.members) != 0 {
				t.Fatalf("created %d projects and %d members, want none", len(f.projects.projects), len(f.access.members))
			}
		})
	}
}

func TestCreateProject_WithoutOwnerRole(t *testing.T) {
	f := newProjectFixture(&fakeRoles{policies: map[uint64][]uint64{}})
	_, err := f.svc.Create(context.Background(), domain.CreateProjectCommand{UserId: 3, Name: "Checkout"})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err = %v, want %v", err, domain.ErrNotFound)
	}
	if len(f.access.members) != 0 {
		t.Fatalf("members = %+v, want none", f.access.members)
	}
}

func TestValidateName_CountsCharacters(t *testing.T) {
	if name, err := validateName(strings.Repeat("é", 255)); err != nil || name != strings.Repeat("é", 255) {
		t.Fatalf("255 two-byte characters = %v, want accepted", err)
	}
	if _, err := validateName(strings.Repeat("é", 256)); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("256 characters = %v, want %v", err, domain.ErrInvalidInput)
	}
}

func TestValidateDescription(t *testing.T) {
	if err := validateDescription(nil); err != nil {
		t.Fatalf("no description = %v, want accepted", err)
	}
	if err := validateDescription(new("")); err != nil {
		t.Fatalf("empty description = %v, want accepted", err)
	}
	if err := validateDescription(new(strings.Repeat("é", 500))); err != nil {
		t.Fatalf("500 two-byte characters = %v, want accepted", err)
	}
	err := validateDescription(new(strings.Repeat("x", 501)))
	if !errors.Is(err, domain.ErrInvalidInput) || err.Error() != "invalid input: description must be at most 500 characters" {
		t.Fatalf("501 characters = %v, want it refused", err)
	}
}

func TestDescriptionCap_EveryCreateAndUpdate(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		save func(description *string) (bool, error)
	}{
		{"create project", func(description *string) (bool, error) {
			f := newProjectFixture(builtInRoles())
			_, err := f.svc.Create(ctx, domain.CreateProjectCommand{UserId: 3, Name: "Checkout", Description: description})
			return len(f.projects.projects) == 1, err
		}},
		{"update project", func(description *string) (bool, error) {
			f := newProjectFixture(builtInRoles())
			created, _ := f.svc.Create(ctx, domain.CreateProjectCommand{UserId: 3, Name: "Checkout"})
			_, err := f.svc.Update(ctx, domain.UpdateProjectCommand{UserId: 4, ProjectId: created.Id, Name: "Checkout", Description: description})
			return f.projects.projects[created.Id].Description != nil, err
		}},
		{"create environment", func(description *string) (bool, error) {
			f := newEnvironmentFixture()
			_, err := f.svc.Create(ctx, domain.CreateEnvironmentCommand{UserId: 3, ProjectId: 2, Name: "Production", Description: description})
			return len(f.environments.environments) == 1, err
		}},
		{"update environment", func(description *string) (bool, error) {
			f := newEnvironmentFixture()
			created, _ := f.svc.Create(ctx, domain.CreateEnvironmentCommand{UserId: 3, ProjectId: 2, Name: "Production"})
			_, err := f.svc.Update(ctx, domain.UpdateEnvironmentCommand{UserId: 4, ProjectId: 2, EnvironmentId: created.Id, Version: 1, Name: "Production", Description: description})
			return f.environments.environments[created.Id].Description != nil, err
		}},
		{"create flag", func(description *string) (bool, error) {
			f := newFlagFixture()
			command := createFlagCommand("dark", domain.BOOLEAN, "true")
			command.Description = description
			_, err := f.svc.Create(ctx, command)
			return len(f.flags.flags) == 1, err
		}},
		{"update flag", func(description *string) (bool, error) {
			f := newFlagFixture()
			created, _ := f.svc.Create(ctx, createFlagCommand("dark", domain.BOOLEAN, "true"))
			command := updateFlagCommand(created.Id, 1, "false")
			command.Description = description
			_, err := f.svc.Update(ctx, command)
			return f.flags.flags[created.Id].Description != nil, err
		}},
		{"create attribute", func(description *string) (bool, error) {
			f := newContextAttributeFixture()
			command := createAttributeCommand("Rider.city", domain.AttributeString)
			command.Description = description
			_, err := f.svc.Create(ctx, command)
			return len(f.attributes.attributes) == 1, err
		}},
		{"update attribute", func(description *string) (bool, error) {
			f := newContextAttributeFixture()
			stored := f.declare("Rider.city", domain.AttributeString)
			_, err := f.svc.Update(ctx, domain.UpdateContextAttributeCommand{UserId: 4, ProjectId: 5, AttributeId: stored.Id, Version: 1, Type: domain.AttributeString, Description: description})
			return f.attributes.attributes[stored.Id].Description != nil, err
		}},
		{"create role", func(description *string) (bool, error) {
			f := newRoleFixture()
			before := len(f.roles.roles)
			_, err := f.svc.Create(ctx, domain.CreateRoleCommand{UserId: 3, ProjectId: 5, Name: "Releasers", Description: description})
			return len(f.roles.roles) == before+1, err
		}},
		{"update role", func(description *string) (bool, error) {
			f := newRoleFixture()
			_, err := f.svc.Update(ctx, domain.UpdateRoleCommand{UserId: 4, ProjectId: 5, RoleId: releaseRoleId, Version: 1, Name: "Release manager", Description: description, PolicyIds: []uint64{2}})
			index := slices.IndexFunc(f.roles.roles, func(role domain.Role) bool { return role.Id == releaseRoleId })
			return f.roles.roles[index].Description != nil, err
		}},
		{"create policy", func(description *string) (bool, error) {
			f := newPolicyFixture()
			before := len(f.policies.policies)
			_, err := f.svc.Create(ctx, domain.CreatePolicyCommand{UserId: 3, ProjectId: 5, ProjectKey: "k5", Name: "Freeze", Description: description, Document: viewerDocument()})
			return len(f.policies.policies) == before+1, err
		}},
		{"update policy", func(description *string) (bool, error) {
			f := newPolicyFixture()
			_, err := f.svc.Update(ctx, domain.UpdatePolicyCommand{UserId: 4, ProjectId: 5, ProjectKey: "k5", PolicyId: 10, Version: 2, Name: "Release", Description: description, Document: viewerDocument()})
			index := slices.IndexFunc(f.policies.policies, func(policy domain.Policy) bool { return policy.Id == 10 })
			return f.policies.policies[index].Description != nil, err
		}},
		{"create rollout strategy", func(description *string) (bool, error) {
			f := newRolloutStrategyFixture()
			_, err := f.svc.Create(ctx, domain.CreateRolloutStrategyCommand{UserId: 3, ProjectId: 5, Name: "Five percent", Description: description, Type: domain.PERCENTAGE, Config: percentageConfig(5)})
			return len(f.strategies.strategies) == 1, err
		}},
		{"update rollout strategy", func(description *string) (bool, error) {
			f := newRolloutStrategyFixture()
			created, _ := f.svc.Create(ctx, domain.CreateRolloutStrategyCommand{UserId: 3, ProjectId: 5, Name: "Five percent", Type: domain.PERCENTAGE, Config: percentageConfig(5)})
			_, err := f.svc.Update(ctx, domain.UpdateRolloutStrategyCommand{UserId: 4, ProjectId: 5, StrategyId: created.Id, Version: 1, Name: "Five percent", Description: description, Type: domain.PERCENTAGE, Config: percentageConfig(5)})
			return f.strategies.strategies[created.Id].Description != nil, err
		}},
		{"create segment", func(description *string) (bool, error) {
			f := newSegmentFixture()
			_, err := f.svc.Create(ctx, domain.CreateSegmentCommand{UserId: 3, ProjectId: 5, Key: "beta", Name: "Beta", Description: description, Expression: `Rider.beta == true`})
			return len(f.segments.segments) == 1, err
		}},
		{"update segment", func(description *string) (bool, error) {
			f := newSegmentFixture()
			created, _ := f.svc.Create(ctx, domain.CreateSegmentCommand{UserId: 3, ProjectId: 5, Key: "beta", Name: "Beta", Expression: `Rider.beta == true`})
			_, err := f.svc.Update(ctx, domain.UpdateSegmentCommand{UserId: 4, ProjectId: 5, SegmentId: created.Id, Version: 1, Name: "Beta", Description: description, Expression: `Rider.beta == true`})
			return f.segments.segments[created.Id].Description != nil, err
		}},
	}
	atTheCap := new(strings.Repeat("é", maxDescriptionLength))
	overTheCap := new(strings.Repeat("é", maxDescriptionLength+1))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if written, err := tt.save(overTheCap); !errors.Is(err, domain.ErrInvalidInput) || !strings.Contains(err.Error(), "description must be at most") || written {
				t.Fatalf("over the cap = written %v, %v; want it refused and nothing written", written, err)
			}
			if written, err := tt.save(atTheCap); err != nil || !written {
				t.Fatalf("at the cap = written %v, %v; want it saved", written, err)
			}
		})
	}
}

func TestValidateName_ControlCharacters(t *testing.T) {
	for _, name := range []string{"a\x00b", "Alice\nBob", "a\tb", "a\x7fb", "a\u0085b", "Alice\u202Etxt", "a\u202Ab", "a\u2066b", "a\u2069b"} {
		if _, err := validateName(name); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("validateName(%q) = %v, want %v", name, err, domain.ErrInvalidInput)
		}
	}
	for _, name := range []string{"Alice Bob", "Anu\u200Dj", "a\u200Cb", "a\u200Fb", "अनुज", "👩\u200D💻"} {
		if got, err := validateName(name); err != nil || got != name {
			t.Fatalf("validateName(%q) = %q, %v, want it accepted", name, got, err)
		}
	}
	if got, err := validateName(" Alice\n"); err != nil || got != "Alice" {
		t.Fatalf("validateName with a trailing newline = %q, %v, want it trimmed", got, err)
	}
}

func TestUpdateProject(t *testing.T) {
	f := newProjectFixture(builtInRoles())
	created, _ := f.svc.Create(context.Background(), domain.CreateProjectCommand{UserId: 3, Name: "Checkout"})

	updated, err := f.svc.Update(context.Background(), domain.UpdateProjectCommand{UserId: 4, ProjectId: created.Id, Name: " Billing "})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Billing" || updated.Description != nil || *updated.UpdatedBy != 4 {
		t.Fatalf("updated = %+v, want the trimmed name updated by user 4", updated)
	}
}

func TestDeleteProject(t *testing.T) {
	f := newProjectFixture(builtInRoles())
	project, _ := f.svc.Create(context.Background(), domain.CreateProjectCommand{UserId: 3, Name: "Checkout"})
	f.environments.environments[1] = domain.Environment{Id: 1, ProjectId: project.Id}

	removed, err := f.svc.Delete(context.Background(), domain.DeleteProjectCommand{UserId: 3, ProjectId: project.Id})
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if removed.Id != project.Id || removed.OrganizationId != project.OrganizationId || removed.Name != project.Name {
		t.Fatalf("removed = %+v, want project %+v", removed, project)
	}
	if !f.projects.projects[project.Id].IsDeleted || !f.environments.environments[1].IsDeleted {
		t.Fatalf("project = %+v, environment = %+v, want both deleted", f.projects.projects[project.Id], f.environments.environments[1])
	}
	deleted := map[string][]uint64{
		"members":     f.access.deletedProjects,
		"roles":       f.roles.deletedProjects,
		"policies":    f.policies.deletedProjects,
		"invitations": f.invitations.deletedProjects,
		"API keys":    f.apiKeys.deletedProjects,
		"flags":       f.flags.deletedProjects,
		"attributes":  f.attributes.deletedProjects,
		"strategies":  f.strategies.deletedProjects,
		"segments":    f.segments.deletedProjects,
		"requests":    f.changeRequests.deletedProjects,
	}
	for kind, projects := range deleted {
		if !slices.Equal(projects, []uint64{project.Id}) {
			t.Fatalf("deleted %s of projects %v, want [%d]", kind, projects, project.Id)
		}
	}

	_, err = f.svc.Delete(context.Background(), domain.DeleteProjectCommand{UserId: 3, ProjectId: project.Id})
	if !errors.Is(err, domain.ErrNotFound) || len(f.access.deletedProjects) != 1 {
		t.Fatalf("second Delete = %v with %d member deletes, want %v and no new delete", err, len(f.access.deletedProjects), domain.ErrNotFound)
	}
}

func TestDeleteProjectsByOrganization(t *testing.T) {
	f := newProjectFixture(builtInRoles())
	f.projects.projects = map[uint64]domain.Project{
		3: {Id: 3, OrganizationId: 4},
		4: {Id: 4, OrganizationId: 4},
		5: {Id: 5, OrganizationId: 6},
	}

	projects, err := f.svc.DeleteByOrganization(context.Background(), domain.DeleteOrganizationCommand{UserId: 3, OrganizationId: 4})
	if err != nil {
		t.Fatalf("DeleteByOrganization: %v", err)
	}
	var ids []uint64
	for _, project := range projects {
		ids = append(ids, project.Id)
	}
	slices.Sort(ids)
	if !slices.Equal(ids, []uint64{3, 4}) {
		t.Fatalf("deleted projects = %v, want [3 4]", ids)
	}
	for id, wantDeleted := range map[uint64]bool{3: true, 4: true, 5: false} {
		if f.projects.projects[id].IsDeleted != wantDeleted {
			t.Fatalf("project %d deleted = %v, want %v", id, f.projects.projects[id].IsDeleted, wantDeleted)
		}
	}
	if !slices.Equal(f.access.deletedProjects, []uint64{3, 4}) || !slices.Equal(f.flags.deletedProjects, []uint64{3, 4}) {
		t.Fatalf("deleted members of %v and flags of %v, want [3 4]", f.access.deletedProjects, f.flags.deletedProjects)
	}
}
