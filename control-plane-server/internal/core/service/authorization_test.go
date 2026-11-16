package service

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type roleSet struct {
	MemberId uint64
	RoleIds  []uint64
	SetBy    uint64
	SetAt    time.Time
}

type fakeAccess struct {
	accesses             map[uint64]domain.Access
	accessArgs           [2]uint64
	targets              map[string]domain.Target
	targetQuery          domain.GetTargetQuery
	members              []domain.ProjectMember
	memberRoles          map[uint64][]uint64
	roleSets             []roleSet
	deletedMembers       [][3]uint64
	deletedProjects      []uint64
	leftProjects         [][3]uint64
	rolesAfterOwnersRead map[uint64][]uint64
}

func (f *fakeAccess) addMember(projectId uint64, userId uint64, roleIds ...uint64) domain.ProjectMember {
	member := domain.ProjectMember{Id: uint64(len(f.members) + 1), ProjectId: projectId, UserId: userId, Version: 1}
	f.members = append(f.members, member)
	if f.memberRoles == nil {
		f.memberRoles = map[uint64][]uint64{}
	}
	f.memberRoles[member.Id] = roleIds
	return member
}

func (f *fakeAccess) FindAccess(_ context.Context, userId uint64) ([]domain.Access, error) {
	f.accessArgs = [2]uint64{userId, 0}
	accesses := []domain.Access{}
	for _, projectId := range slices.Sorted(maps.Keys(f.accesses)) {
		accesses = append(accesses, f.accesses[projectId])
	}
	return accesses, nil
}

func (f *fakeAccess) FindAccessPage(ctx context.Context, userId uint64, page domain.PageRequest) (domain.Page[domain.Access], error) {
	accesses, err := f.FindAccess(ctx, userId)
	result := domain.Page[domain.Access]{Items: []domain.Access{}}
	for _, access := range accesses {
		if access.ProjectId <= page.Cursor {
			continue
		}
		if len(result.Items) == page.Limit {
			cursor := result.Items[page.Limit-1].ProjectId
			result.NextCursor = &cursor
			break
		}
		result.Items = append(result.Items, access)
	}
	return result, err
}

func (f *fakeAccess) FindOrganizationAccess(ctx context.Context, userId uint64, organizationId uint64, page domain.PageRequest) (domain.Page[domain.Access], error) {
	accesses, err := f.FindAccessPage(ctx, userId, page)
	f.accessArgs = [2]uint64{userId, organizationId}
	return accesses, err
}

func (f *fakeAccess) FindProjectAccess(_ context.Context, userId uint64, projectId uint64) (domain.Access, error) {
	f.accessArgs = [2]uint64{userId, projectId}
	if access, ok := f.accesses[projectId]; ok {
		return access, nil
	}
	member, err := f.FindProjectMember(context.Background(), projectId, userId)
	if err != nil {
		return domain.Access{}, err
	}
	return domain.Access{ProjectId: projectId, Owner: slices.Contains(f.memberRoles[member.Id], ownerRoleId)}, nil
}

func (f *fakeAccess) FindTarget(_ context.Context, userId uint64, projectKey string, environmentId uint64, environmentKey string) (domain.Target, error) {
	f.targetQuery = domain.GetTargetQuery{UserId: userId, ProjectKey: projectKey, EnvironmentId: environmentId, EnvironmentKey: environmentKey}
	target, ok := f.targets[projectKey]
	if !ok {
		return domain.Target{}, domain.ErrNotFound
	}
	return target, nil
}

func (f *fakeAccess) FindProjectTarget(_ context.Context, projectKey string, environmentId uint64, environmentKey string) (domain.Target, error) {
	f.targetQuery = domain.GetTargetQuery{ProjectKey: projectKey, EnvironmentId: environmentId, EnvironmentKey: environmentKey}
	target, ok := f.targets[projectKey]
	if !ok {
		return domain.Target{}, domain.ErrNotFound
	}
	return domain.Target{Project: target.Project, Environment: target.Environment}, nil
}

func (f *fakeAccess) FindMembers(context.Context, uint64, domain.PageRequest) (domain.Page[domain.Member], error) {
	return domain.Page[domain.Member]{}, nil
}

func (f *fakeAccess) FindMember(ctx context.Context, projectId uint64, userId uint64) (domain.Member, error) {
	member, err := f.FindProjectMember(ctx, projectId, userId)
	if err != nil {
		return domain.Member{}, err
	}
	return domain.Member{UserId: member.UserId, Policy: member.Policy, Version: member.Version}, nil
}

func (f *fakeAccess) FindProjectMember(_ context.Context, projectId uint64, userId uint64) (domain.ProjectMember, error) {
	for _, member := range f.members {
		if !member.IsDeleted && member.ProjectId == projectId && member.UserId == userId {
			return member, nil
		}
	}
	return domain.ProjectMember{}, domain.ErrNotFound
}

func (f *fakeAccess) CreateMember(ctx context.Context, member domain.ProjectMember) (domain.ProjectMember, error) {
	if _, err := f.FindProjectMember(ctx, member.ProjectId, member.UserId); err == nil {
		return domain.ProjectMember{}, domain.ErrAlreadyMember
	}
	member.Id = uint64(len(f.members) + 1)
	f.members = append(f.members, member)
	return member, nil
}

func (f *fakeAccess) SetMemberRoles(_ context.Context, memberId uint64, roleIds []uint64, setBy uint64, setAt time.Time) error {
	if f.memberRoles == nil {
		f.memberRoles = map[uint64][]uint64{}
	}
	f.memberRoles[memberId] = slices.Clone(roleIds)
	f.roleSets = append(f.roleSets, roleSet{MemberId: memberId, RoleIds: slices.Clone(roleIds), SetBy: setBy, SetAt: setAt})
	return nil
}

func (f *fakeAccess) BumpMemberVersion(_ context.Context, projectId uint64, userId uint64, version uint64, updatedBy uint64) (domain.ProjectMember, error) {
	for i, member := range f.members {
		if !member.IsDeleted && member.ProjectId == projectId && member.UserId == userId && member.Version == version {
			f.members[i].Version, f.members[i].UpdatedBy = version+1, &updatedBy
			return f.members[i], nil
		}
	}
	return domain.ProjectMember{}, domain.ErrNotFound
}

func (f *fakeAccess) SetMemberPolicy(_ context.Context, projectId uint64, userId uint64, version uint64, policy domain.PolicyDocument, updatedBy uint64) (domain.ProjectMember, error) {
	for i, member := range f.members {
		if !member.IsDeleted && member.ProjectId == projectId && member.UserId == userId && member.Version == version {
			f.members[i].Policy, f.members[i].Version, f.members[i].UpdatedBy = &policy, version+1, &updatedBy
			return f.members[i], nil
		}
	}
	return domain.ProjectMember{}, domain.ErrNotFound
}

func (f *fakeAccess) RemoveMemberPolicy(_ context.Context, projectId uint64, userId uint64, version uint64, updatedBy uint64) (domain.ProjectMember, error) {
	for i, member := range f.members {
		if !member.IsDeleted && member.ProjectId == projectId && member.UserId == userId && member.Version == version {
			f.members[i].Policy, f.members[i].Version, f.members[i].UpdatedBy = nil, version+1, &updatedBy
			return f.members[i], nil
		}
	}
	return domain.ProjectMember{}, domain.ErrNotFound
}

func (f *fakeAccess) FindProjectOwners(_ context.Context, projectId uint64) ([]domain.ProjectMember, error) {
	var owners []domain.ProjectMember
	for _, member := range f.members {
		if !member.IsDeleted && member.ProjectId == projectId && slices.Contains(f.memberRoles[member.Id], ownerRoleId) {
			owners = append(owners, member)
		}
	}
	for i, member := range f.members {
		if roleIds, ok := f.rolesAfterOwnersRead[member.UserId]; ok && !member.IsDeleted && member.ProjectId == projectId {
			f.members[i].Version++
			f.memberRoles[member.Id] = roleIds
		}
	}
	return owners, nil
}

func (f *fakeAccess) DeleteMember(_ context.Context, projectId uint64, userId uint64, version uint64, deletedBy uint64) error {
	for i, member := range f.members {
		if !member.IsDeleted && member.ProjectId == projectId && member.UserId == userId && member.Version == version {
			f.members[i].IsDeleted = true
			f.deletedMembers = append(f.deletedMembers, [3]uint64{projectId, userId, deletedBy})
			return nil
		}
	}
	return domain.ErrNotFound
}

func (f *fakeAccess) DeleteMembershipsInOrganization(_ context.Context, organizationId uint64, userId uint64, deletedBy uint64) ([]uint64, error) {
	f.leftProjects = append(f.leftProjects, [3]uint64{organizationId, userId, deletedBy})
	var projectIds []uint64
	for _, member := range f.members {
		if member.UserId == userId {
			projectIds = append(projectIds, member.ProjectId)
		}
	}
	return projectIds, nil
}

func (f *fakeAccess) DeleteProjectMembers(_ context.Context, projectIds []uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectIds...)
	return nil
}

type fakeActions []domain.Action

func (f fakeActions) FindAll(context.Context) ([]domain.Action, error) {
	return f, nil
}

func TestGetTarget(t *testing.T) {
	checkout := domain.Target{
		Project:     domain.Project{Id: 2, Key: "checkout"},
		Environment: &domain.Environment{Id: 9, ProjectId: 2, Key: "production"},
		Access:      domain.Access{ProjectId: 2, ProjectKey: "checkout", Roles: []string{domain.EditorRole}, Documents: []domain.PolicyDocument{editorDocument()}},
	}
	access := &fakeAccess{targets: map[string]domain.Target{"checkout": checkout}}
	svc := NewAuthorizationDomainService(access, fakeActions{}, newFakeOrganizations())

	query := domain.GetTargetQuery{UserId: 1, ProjectKey: "checkout", EnvironmentId: 9}
	got, err := svc.GetTarget(context.Background(), query)
	if err != nil || !reflect.DeepEqual(got, checkout) {
		t.Fatalf("GetTarget = %+v, %v, want %+v", got, err, checkout)
	}
	if access.targetQuery != query {
		t.Fatalf("FindTarget args = %+v, want %+v", access.targetQuery, query)
	}
	byKey := domain.GetTargetQuery{UserId: 1, ProjectKey: "checkout", EnvironmentKey: "production"}
	if _, err := svc.GetTarget(context.Background(), byKey); err != nil || access.targetQuery != byKey {
		t.Fatalf("GetTarget by environment key: args = %+v, %v, want %+v", access.targetQuery, err, byKey)
	}

	if _, err := svc.GetTarget(context.Background(), domain.GetTargetQuery{UserId: 1, ProjectKey: "missing"}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetTarget of an unknown project err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestGetTarget_ApiKey(t *testing.T) {
	checkout := domain.Target{
		Project:     domain.Project{Id: 2, Key: "checkout"},
		Environment: &domain.Environment{Id: 9, ProjectId: 2, Key: "production"},
		Access:      domain.Access{ProjectId: 2, ProjectKey: "checkout", Owner: true},
	}
	access := &fakeAccess{targets: map[string]domain.Target{"checkout": checkout, "billing": {Project: domain.Project{Id: 3, Key: "billing"}}}}
	svc := NewAuthorizationDomainService(access, fakeActions{}, newFakeOrganizations())
	apiKey := domain.AuthenticatedApiKey{Id: 12, ProjectId: 2, ProjectKey: "checkout", Scopes: []string{domain.EnvironmentRead, domain.FlagUpdate}, CreatedBy: 3}

	got, err := svc.GetTarget(context.Background(), domain.GetTargetQuery{ApiKey: &apiKey, ProjectKey: "checkout", EnvironmentId: 9})
	if err != nil {
		t.Fatalf("GetTarget: %v", err)
	}
	if access.targetQuery != (domain.GetTargetQuery{ProjectKey: "checkout", EnvironmentId: 9}) {
		t.Fatalf("FindProjectTarget args = %+v, want checkout and environment 9", access.targetQuery)
	}
	want := domain.Access{
		ProjectId:  2,
		ProjectKey: "checkout",
		Documents:  []domain.PolicyDocument{document(domain.Statement{Effect: domain.ALLOW, Actions: []string{domain.EnvironmentRead, domain.FlagUpdate}, Resources: []string{"project/checkout"}})},
	}
	if !reflect.DeepEqual(got.Project, checkout.Project) || !reflect.DeepEqual(got.Environment, checkout.Environment) || !reflect.DeepEqual(got.Access, want) {
		t.Fatalf("GetTarget = %+v, want the project, environment and the key's access %+v", got, want)
	}
	if _, err := svc.GetTarget(context.Background(), domain.GetTargetQuery{ApiKey: &apiKey, ProjectKey: "checkout", EnvironmentKey: "production"}); err != nil ||
		access.targetQuery != (domain.GetTargetQuery{ProjectKey: "checkout", EnvironmentKey: "production"}) {
		t.Fatalf("FindProjectTarget args = %+v, %v, want checkout and environment production", access.targetQuery, err)
	}

	if _, err := svc.GetTarget(context.Background(), domain.GetTargetQuery{ApiKey: &apiKey, ProjectKey: "billing"}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetTarget of another project err = %v, want %v", err, domain.ErrNotFound)
	}
	missing := apiKey
	missing.ProjectKey = "missing"
	if _, err := svc.GetTarget(context.Background(), domain.GetTargetQuery{ApiKey: &missing, ProjectKey: "missing"}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetTarget of a missing project err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestApiKeyAccess(t *testing.T) {
	access := apiKeyAccess(domain.AuthenticatedApiKey{Id: 12, ProjectId: 2, ProjectKey: "checkout", Scopes: []string{domain.ApiKeyCreate, domain.EnvironmentRead, domain.ProjectRead}})
	tests := []struct {
		action   string
		resource string
		want     error
	}{
		{domain.ProjectRead, "project/checkout", nil},
		{domain.EnvironmentRead, "project/checkout/environment/production", nil},
		{domain.EnvironmentRead, "project/checkout/environment/*", nil},
		{domain.FlagUpdate, "project/checkout/environment/production", domain.ErrForbidden},
		{domain.ProjectRead, "project/billing", domain.ErrForbidden},
		{domain.RoleManage, "project/checkout", domain.ErrForbidden},
		{domain.ApiKeyCreate, "project/checkout", domain.ErrForbidden},
	}
	for _, tt := range tests {
		if err := decide(access, tt.action, tt.resource); !errors.Is(err, tt.want) {
			t.Errorf("decide(%s, %s) = %v, want %v", tt.action, tt.resource, err, tt.want)
		}
	}
}

func TestAuthorize(t *testing.T) {
	editor := domain.Access{ProjectId: 2, Roles: []string{domain.EditorRole}, Documents: []domain.PolicyDocument{editorDocument()}}
	tests := []struct {
		name     string
		access   domain.Access
		action   string
		resource string
		want     error
	}{
		{"allowed", editor, domain.FlagUpdate, "project/k2/environment/production", nil},
		{"denied", editor, domain.FlagDelete, "project/k2/environment/production", domain.ErrForbidden},
		{"owner", domain.Access{ProjectId: 2, Owner: true}, domain.ProjectDelete, "project/k2", nil},
	}
	svc := NewAuthorizationDomainService(&fakeAccess{}, fakeActions{}, newFakeOrganizations())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := domain.AuthorizeQuery{Access: tt.access, Action: tt.action, Resource: tt.resource}
			if err := svc.Authorize(context.Background(), query); !errors.Is(err, tt.want) {
				t.Fatalf("Authorize = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestAuthorize_UnsupportedSchema(t *testing.T) {
	stored := domain.Access{ProjectId: 2, Documents: []domain.PolicyDocument{{Schema: "v2", Statements: editorDocument().Statements}}}
	query := domain.AuthorizeQuery{Access: stored, Action: domain.FlagUpdate, Resource: "project/k2/environment/production"}

	err := NewAuthorizationDomainService(&fakeAccess{}, fakeActions{}, newFakeOrganizations()).Authorize(context.Background(), query)
	if err == nil || errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("err = %v, want an unsupported schema error", err)
	}
}

func TestListProjectAccess(t *testing.T) {
	denied := domain.Access{ProjectId: 4, ProjectKey: "billing", Documents: []domain.PolicyDocument{viewerDocument(), document(statement(domain.DENY, domain.ProjectRead, "*"))}}
	viewer := domain.Access{ProjectId: 7, ProjectKey: "search", Documents: []domain.PolicyDocument{viewerDocument()}}
	access := &fakeAccess{accesses: map[uint64]domain.Access{4: denied, 7: viewer}}

	got, err := NewAuthorizationDomainService(access, fakeActions{}, newFakeOrganizations()).ListProjectAccess(context.Background(), domain.ListProjectAccessQuery{UserId: 1})
	if err != nil {
		t.Fatalf("ListProjectAccess: %v", err)
	}
	if want := []domain.Access{viewer}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ListProjectAccess = %+v, want %+v", got, want)
	}
	if access.accessArgs != [2]uint64{1, 0} {
		t.Fatalf("FindAccess args = %v, want user 1, every project", access.accessArgs)
	}
}

func TestListProjectAccess_UnsupportedSchema(t *testing.T) {
	stored := domain.Access{ProjectId: 7, ProjectKey: "search", Documents: []domain.PolicyDocument{{Schema: "v2", Statements: viewerDocument().Statements}}}
	access := &fakeAccess{accesses: map[uint64]domain.Access{7: stored}}

	_, err := NewAuthorizationDomainService(access, fakeActions{}, newFakeOrganizations()).ListProjectAccess(context.Background(), domain.ListProjectAccessQuery{UserId: 1})
	if err == nil || errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("err = %v, want an unsupported schema error", err)
	}
}

func TestListActions(t *testing.T) {
	actions := fakeActions{{Id: 1, Name: domain.ProjectRead}, {Id: 13, Name: domain.EnvironmentRead}}
	got, err := NewAuthorizationDomainService(&fakeAccess{}, actions, newFakeOrganizations()).ListActions(context.Background())
	if err != nil || !reflect.DeepEqual(got, []domain.Action(actions)) {
		t.Fatalf("ListActions = %+v, %v, want %+v", got, err, actions)
	}
}

func TestAuthorizeOrganization(t *testing.T) {
	organizations := newFakeOrganizations()
	organizations.addMember(4, 1, domain.OWNER)
	organizations.addMember(4, 2, domain.ADMIN)
	organizations.addMember(4, 3, domain.MEMBER)
	svc := NewAuthorizationDomainService(&fakeAccess{}, fakeActions{}, organizations)

	tests := []struct {
		userId uint64
		action string
		want   error
	}{
		{1, domain.OrganizationDelete, nil},
		{1, domain.ProjectCreate, nil},
		{2, domain.OrganizationMemberManage, nil},
		{2, domain.ProjectCreate, nil},
		{1, domain.OrganizationAuditLogRead, nil},
		{2, domain.OrganizationAuditLogRead, nil},
		{2, domain.OrganizationDelete, domain.ErrForbidden},
		{3, domain.OrganizationRead, nil},
		{3, domain.OrganizationUpdate, domain.ErrForbidden},
		{3, domain.ProjectCreate, domain.ErrForbidden},
		{3, domain.OrganizationAuditLogRead, domain.ErrForbidden},
		{3, domain.ProjectRead, domain.ErrForbidden},
		{9, domain.OrganizationRead, domain.ErrNotFound},
	}
	for _, tt := range tests {
		err := svc.AuthorizeOrganization(context.Background(), domain.AuthorizeOrganizationQuery{UserId: tt.userId, OrganizationId: 4, Action: tt.action})
		if !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
			t.Fatalf("user %d %s = %v, want %v", tt.userId, tt.action, err, tt.want)
		}
	}
}
