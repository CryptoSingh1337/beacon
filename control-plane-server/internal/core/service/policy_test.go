package service

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakePolicies struct {
	policies         []domain.Policy
	concurrentUpdate bool
	inUse            map[uint64]bool
	deleted          [][3]uint64
	deletedProjects  []uint64
}

func builtInPolicies() *fakePolicies {
	return &fakePolicies{policies: []domain.Policy{
		{Id: 1, Name: "Full access", Document: fullDocument(), Version: 1},
		{Id: 2, Name: "Editor access", Document: editorDocument(), Version: 1},
		{Id: 3, Name: "Viewer access", Document: viewerDocument(), Version: 1},
	}}
}

func (f *fakePolicies) visible(policy domain.Policy, projectId uint64) bool {
	return !policy.IsDeleted && (policy.ProjectId == nil || *policy.ProjectId == projectId)
}

func (f *fakePolicies) FindByProject(_ context.Context, projectId uint64, _ domain.PageRequest) (domain.Page[domain.Policy], error) {
	var policies []domain.Policy
	for _, policy := range f.policies {
		if f.visible(policy, projectId) {
			policies = append(policies, policy)
		}
	}
	return domain.Page[domain.Policy]{Items: policies}, nil
}

func (f *fakePolicies) FindByName(_ context.Context, projectId uint64, name string) (domain.Policy, error) {
	for _, policy := range f.policies {
		if strings.EqualFold(policy.Name, name) && f.visible(policy, projectId) {
			return policy, nil
		}
	}
	return domain.Policy{}, domain.ErrNotFound
}

func (f *fakePolicies) FindByIds(_ context.Context, projectId uint64, ids []uint64) ([]domain.Policy, error) {
	var policies []domain.Policy
	for _, policy := range f.policies {
		if slices.Contains(ids, policy.Id) && f.visible(policy, projectId) {
			policies = append(policies, policy)
		}
	}
	return policies, nil
}

func (f *fakePolicies) IsInUse(_ context.Context, id uint64) (bool, error) {
	return f.inUse[id], nil
}

func (f *fakePolicies) Create(_ context.Context, policy domain.Policy) (domain.Policy, error) {
	policy.Id, policy.Version = uint64(100+len(f.policies)), 1
	f.policies = append(f.policies, policy)
	return policy, nil
}

func (f *fakePolicies) Update(_ context.Context, policy domain.Policy) (domain.Policy, error) {
	for i, stored := range f.policies {
		if stored.Id == policy.Id && !stored.IsDeleted && stored.ProjectId != nil && *stored.ProjectId == *policy.ProjectId {
			if f.concurrentUpdate || stored.Version != policy.Version {
				return domain.Policy{}, domain.ErrNotFound
			}
			f.policies[i].Name, f.policies[i].Description, f.policies[i].Document = policy.Name, policy.Description, policy.Document
			f.policies[i].Version, f.policies[i].UpdatedBy = stored.Version+1, policy.UpdatedBy
			return f.policies[i], nil
		}
	}
	return domain.Policy{}, domain.ErrNotFound
}

func (f *fakePolicies) Delete(_ context.Context, projectId uint64, id uint64, deletedBy uint64) error {
	f.deleted = append(f.deleted, [3]uint64{projectId, id, deletedBy})
	return nil
}

func (f *fakePolicies) DeleteByProjects(_ context.Context, projectIds []uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectIds...)
	return nil
}

func statement(effect domain.Effect, action string, resource string) domain.Statement {
	return domain.Statement{Effect: effect, Actions: []string{action}, Resources: []string{resource}}
}

func document(statements ...domain.Statement) domain.PolicyDocument {
	return domain.PolicyDocument{Schema: domain.PolicySchema, Statements: statements}
}

func fullDocument() domain.PolicyDocument {
	return document(statement(domain.ALLOW, "*", "*"))
}

func editorDocument() domain.PolicyDocument {
	return document(domain.Statement{
		Effect:    domain.ALLOW,
		Actions:   []string{domain.ProjectRead, domain.EnvironmentCreate, domain.EnvironmentRead, domain.EnvironmentUpdate, domain.FlagCreate, domain.FlagUpdate},
		Resources: []string{"project/*"},
	})
}

func viewerDocument() domain.PolicyDocument {
	return document(domain.Statement{Effect: domain.ALLOW, Actions: []string{domain.ProjectRead, domain.EnvironmentRead}, Resources: []string{"project/*"}})
}

func repeated[T any](value T, count int) []T {
	values := make([]T, count)
	for i := range values {
		values[i] = value
	}
	return values
}

func TestValidatePolicyDocument(t *testing.T) {
	valid := statement(domain.ALLOW, domain.FlagUpdate, "project/*")
	tests := []struct {
		name     string
		document domain.PolicyDocument
		valid    bool
	}{
		{"every project resource", document(valid), true},
		{"the project by key", document(statement(domain.ALLOW, domain.ProjectRead, "project/k5")), true},
		{"a project key pattern", document(statement(domain.ALLOW, domain.ProjectRead, "project/k*")), true},
		{"an environment", document(statement(domain.DENY, domain.FlagDelete, "project/k5/environment/production")), true},
		{"an environment pattern", document(statement(domain.ALLOW, domain.EnvironmentRead, "project/*/environment/prod-*")), true},
		{"everything", document(statement(domain.ALLOW, "*", "*")), true},
		{"an action pattern", document(statement(domain.ALLOW, "flag:*", "project/*/environment/staging")), true},
		{"an environment action on the project", document(statement(domain.ALLOW, domain.EnvironmentDelete, "project/k5")), true},
		{"20 statements", document(repeated(valid, 20)...), true},
		{"20 actions and resources", document(domain.Statement{Effect: domain.ALLOW, Actions: repeated(domain.FlagUpdate, 20), Resources: repeated("project/*", 20)}), true},
		{"no schema", domain.PolicyDocument{Statements: []domain.Statement{valid}}, false},
		{"another schema", domain.PolicyDocument{Schema: "v2", Statements: []domain.Statement{valid}}, false},
		{"no statements", document(), false},
		{"21 statements", document(repeated(valid, 21)...), false},
		{"lowercase effect", document(statement("allow", domain.FlagUpdate, "project/*")), false},
		{"missing effect", document(statement("", domain.FlagUpdate, "project/*")), false},
		{"no actions", document(domain.Statement{Effect: domain.ALLOW, Resources: []string{"project/*"}}), false},
		{"21 actions", document(domain.Statement{Effect: domain.ALLOW, Actions: repeated(domain.FlagUpdate, 21), Resources: []string{"project/*"}}), false},
		{"no resources", document(domain.Statement{Effect: domain.ALLOW, Actions: []string{domain.FlagUpdate}}), false},
		{"21 resources", document(domain.Statement{Effect: domain.ALLOW, Actions: []string{domain.FlagUpdate}, Resources: repeated("project/*", 21)}), false},
		{"malformed action", document(statement(domain.ALLOW, "flag update", "project/*")), false},
		{"uppercase action", document(statement(domain.ALLOW, "Flag:update", "project/*")), false},
		{"long action", document(statement(domain.ALLOW, strings.Repeat("a", 125)+":read", "project/*")), false},
		{"unknown action", document(statement(domain.ALLOW, "flag:archive", "project/*")), false},
		{"action pattern matching nothing", document(statement(domain.ALLOW, "deploy:*", "project/*")), false},
		{"owner-only action", document(statement(domain.ALLOW, domain.RoleManage, "project/*")), false},
		{"another owner-only action", document(statement(domain.ALLOW, domain.MemberManage, "*")), false},
		{"an API key action", document(statement(domain.ALLOW, domain.ApiKeyCreate, "project/*")), false},
		{"every API key action", document(statement(domain.ALLOW, "api_key:*", "project/*")), false},
		{"project action on an environment", document(statement(domain.DENY, domain.ProjectDelete, "project/*/environment/prod")), false},
		{"relative resource", document(statement(domain.ALLOW, domain.FlagUpdate, "environment/production")), false},
		{"bare project", document(statement(domain.ALLOW, domain.ProjectRead, "project")), false},
		{"flag resource", document(statement(domain.ALLOW, domain.FlagUpdate, "project/*/environment/prod/flag/checkout")), false},
		{"app-wide resource", document(statement(domain.ALLOW, domain.FlagUpdate, "agent/release-bot")), false},
		{"uppercase environment", document(statement(domain.ALLOW, domain.FlagUpdate, "project/*/environment/Prod")), false},
		{"trailing slash", document(statement(domain.ALLOW, domain.FlagUpdate, "project/*/environment/prod/")), false},
		{"long resource", document(statement(domain.ALLOW, domain.FlagUpdate, "project/k5/environment/"+strings.Repeat("e", 150))), false},
		{"another project", document(statement(domain.ALLOW, domain.FlagUpdate, "project/k6/environment/prod")), false},
		{"a key pattern missing the project", document(statement(domain.ALLOW, domain.ProjectRead, "project/x*")), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePolicyDocument(tt.document, "k5")
			if tt.valid && err != nil {
				t.Fatalf("validatePolicyDocument = %v, want valid", err)
			}
			if !tt.valid && !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("validatePolicyDocument = %v, want %v", err, domain.ErrInvalidInput)
			}
		})
	}
}

func TestValidatePolicyDocument_SeededBuiltIns(t *testing.T) {
	migration, err := os.ReadFile("../../../migrations/000011_policies.up.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	seeded := regexp.MustCompile(`'(\{"schema"[^']*)'`).FindAllStringSubmatch(string(migration), -1)
	if len(seeded) != 3 {
		t.Fatalf("found %d seeded documents, want 3", len(seeded))
	}
	var documents []domain.PolicyDocument
	for _, match := range seeded {
		var parsed struct {
			Schema     string `json:"schema"`
			Statements []struct {
				Effect    domain.Effect `json:"effect"`
				Actions   []string      `json:"actions"`
				Resources []string      `json:"resources"`
			} `json:"statements"`
		}
		if err := json.Unmarshal([]byte(match[1]), &parsed); err != nil {
			t.Fatalf("parse %s: %v", match[1], err)
		}
		parsedDocument := domain.PolicyDocument{Schema: parsed.Schema}
		for _, s := range parsed.Statements {
			parsedDocument.Statements = append(parsedDocument.Statements, domain.Statement{Effect: s.Effect, Actions: s.Actions, Resources: s.Resources})
		}
		if err := validatePolicyDocument(parsedDocument, "k5"); err != nil {
			t.Fatalf("seeded document %s: %v", match[1], err)
		}
		documents = append(documents, parsedDocument)
	}
	want := []domain.PolicyDocument{fullDocument(), editorDocument(), viewerDocument()}
	if !reflect.DeepEqual(documents, want) {
		t.Fatalf("seeded documents = %+v, want %+v", documents, want)
	}
}

func TestMatches(t *testing.T) {
	tests := []struct {
		pattern string
		value   string
		want    bool
	}{
		{"*", "project/k/environment/e", true},
		{"*", domain.FlagUpdate, true},
		{"project/*", "project/k", true},
		{"project/*", "project/k/environment/e", false},
		{"project/*/environment/prod", "project/k/environment/production", false},
		{"project/*/environment/prod*", "project/k/environment/production", true},
		{"flag:*", domain.FlagUpdate, true},
		{"flag:*", domain.EnvironmentRead, false},
		{"[", "[", false},
	}
	for _, tt := range tests {
		if got := matches(tt.pattern, tt.value); got != tt.want {
			t.Errorf("matches(%q, %q) = %v, want %v", tt.pattern, tt.value, got, tt.want)
		}
	}
}

func TestMatches_SameAsPathMatch(t *testing.T) {
	inputs := []string{""}
	for length := 1; length <= 5; length++ {
		for _, shorter := range inputs {
			if len(shorter) == length-1 {
				for _, char := range []string{"a", "b", "*", "/"} {
					inputs = append(inputs, shorter+char)
				}
			}
		}
	}
	patterns := append([]string{"a?", "?", "*?b", "[ab]*", "[!a]", "[", `\*`, `a\`}, inputs...)
	for _, pattern := range patterns {
		for _, value := range inputs {
			matched, err := path.Match(pattern, value)
			want := pattern == "*" || (err == nil && matched)
			if got := matches(pattern, value); got != want {
				t.Fatalf("matches(%q, %q) = %v, want %v", pattern, value, got, want)
			}
		}
	}
}

func TestAllowedResources_AgreesWithDecide(t *testing.T) {
	environments := []domain.Environment{{Id: 1, Key: "production"}, {Id: 2, Key: "staging"}, {Id: 3, Key: "prod-eu"}}
	resources := checkedResources("k5", environments)
	allowAll := statement(domain.ALLOW, "*", "*")
	tests := []struct {
		name      string
		documents []domain.PolicyDocument
	}{
		{"no documents", nil},
		{"full", []domain.PolicyDocument{fullDocument()}},
		{"editor", []domain.PolicyDocument{editorDocument()}},
		{"viewer", []domain.PolicyDocument{viewerDocument()}},
		{"editor denied flags in production", []domain.PolicyDocument{editorDocument(), document(statement(domain.DENY, domain.FlagUpdate, "project/*/environment/production"))}},
		{"flags on an environment glob", []domain.PolicyDocument{document(statement(domain.ALLOW, "flag:*", "project/*/environment/prod*"))}},
		{"flags on every environment", []domain.PolicyDocument{document(statement(domain.ALLOW, "flag:*", "project/k5/environment/*"))}},
		{"another project", []domain.PolicyDocument{document(statement(domain.ALLOW, "*", "project/other"), statement(domain.ALLOW, "*", "project/other/environment/*"))}},
		{"one environment by name", []domain.PolicyDocument{document(
			domain.Statement{Effect: domain.ALLOW, Actions: []string{domain.EnvironmentRead, domain.FlagUpdate}, Resources: []string{"project/k5/environment/production"}},
			statement(domain.ALLOW, domain.ProjectRead, "project/k5"),
		)}},
		{"everything but environments", []domain.PolicyDocument{document(allowAll, statement(domain.DENY, "*", "project/k5/environment/*"))}},
		{"everything but the project", []domain.PolicyDocument{document(allowAll, statement(domain.DENY, "project:*", "project/k5"))}},
		{"deny in a second document", []domain.PolicyDocument{fullDocument(), document(statement(domain.DENY, "environment:*", "project/*/environment/staging"))}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			allowed, err := allowedResources(context.Background(), tt.documents, resources)
			if err != nil {
				t.Fatalf("allowedResources: %v", err)
			}
			access := domain.Access{ProjectId: 5, ProjectKey: "k5", Documents: tt.documents}
			for action, resourceType := range domain.ActionResourceTypes {
				for i, resource := range resources[resourceType] {
					if want := decide(access, action, resource) == nil; allowed[action][i] != want {
						t.Errorf("%s on %s = %v, want %v as decide says", action, resource, allowed[action][i], want)
					}
				}
			}
		})
	}
}

func TestAllowedResources_Fails(t *testing.T) {
	resources := checkedResources("k5", nil)
	unsupported := []domain.PolicyDocument{{Schema: "v0", Statements: []domain.Statement{statement(domain.ALLOW, "*", "*")}}}
	if _, err := allowedResources(context.Background(), unsupported, resources); err == nil || !strings.Contains(err.Error(), "unsupported policy schema") {
		t.Fatalf("allowedResources with schema v0 = %v, want an unsupported schema error", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := allowedResources(ctx, []domain.PolicyDocument{fullDocument()}, resources); !errors.Is(err, context.Canceled) {
		t.Fatalf("allowedResources after a cancel = %v, want %v", err, context.Canceled)
	}
}

func TestCovers(t *testing.T) {
	tests := []struct {
		pattern  string
		resource string
		want     bool
	}{
		{"*", "project/k/environment/e/flag/f", true},
		{"project/k", "project/k", true},
		{"project/k", "project/k/environment/e", true},
		{"project/*", "project/k/environment/e", true},
		{"project/other", "project/k/environment/e", false},
		{"project/*/environment/e", "project/k/environment/e", true},
		{"project/*/environment/e", "project/k/environment/e/flag/f", true},
		{"project/*/environment/e", "project/k/environment/other/flag/f", false},
		{"project/*/environment/prod", "project/k/environment/production", false},
		{"project/*/environment/e", "project/k", false},
	}
	for _, tt := range tests {
		if got := covers(tt.pattern, tt.resource); got != tt.want {
			t.Errorf("covers(%q, %q) = %v, want %v", tt.pattern, tt.resource, got, tt.want)
		}
	}
}

func TestDecide(t *testing.T) {
	production, staging := "project/k5/environment/production", "project/k5/environment/staging"
	denyProduction := document(statement(domain.DENY, domain.FlagUpdate, "project/*/environment/production"))
	tests := []struct {
		name     string
		access   domain.Access
		action   string
		resource string
		want     error
	}{
		{"owner", domain.Access{Owner: true}, domain.ProjectDelete, "project/k5", nil},
		{"owner despite a deny", domain.Access{Owner: true, Documents: []domain.PolicyDocument{document(statement(domain.DENY, "*", "*"))}}, domain.ProjectDelete, "project/k5", nil},
		{"owner on an owner-only action", domain.Access{Owner: true}, domain.MemberManage, "project/k5", nil},
		{"owner-only action under full access", domain.Access{Documents: []domain.PolicyDocument{fullDocument()}}, domain.RoleManage, "project/k5", domain.ErrForbidden},
		{"owner on an API key action", domain.Access{Owner: true}, domain.ApiKeyCreate, "project/k5", nil},
		{"API key action under full access", domain.Access{Documents: []domain.PolicyDocument{fullDocument()}}, domain.ApiKeyCreate, "project/k5", domain.ErrForbidden},
		{"full access", domain.Access{Documents: []domain.PolicyDocument{fullDocument()}}, domain.ProjectDelete, "project/k5", nil},
		{"editor updates a flag", domain.Access{Documents: []domain.PolicyDocument{editorDocument()}}, domain.FlagUpdate, production, nil},
		{"editor deletes a flag", domain.Access{Documents: []domain.PolicyDocument{editorDocument()}}, domain.FlagDelete, production, domain.ErrForbidden},
		{"editor updates the project", domain.Access{Documents: []domain.PolicyDocument{editorDocument()}}, domain.ProjectUpdate, "project/k5", domain.ErrForbidden},
		{"viewer reads flags", domain.Access{Documents: []domain.PolicyDocument{viewerDocument()}}, domain.EnvironmentRead, staging, nil},
		{"deny beats allow", domain.Access{Documents: []domain.PolicyDocument{editorDocument(), denyProduction}}, domain.FlagUpdate, production, domain.ErrForbidden},
		{"deny elsewhere", domain.Access{Documents: []domain.PolicyDocument{editorDocument(), denyProduction}}, domain.FlagUpdate, staging, nil},
		{"deny of another action", domain.Access{Documents: []domain.PolicyDocument{editorDocument(), denyProduction}}, domain.EnvironmentRead, production, nil},
		{"allow in a later document", domain.Access{Documents: []domain.PolicyDocument{viewerDocument(), document(statement(domain.ALLOW, domain.FlagDelete, "project/*/environment/staging"))}}, domain.FlagDelete, staging, nil},
		{"allow in another environment", domain.Access{Documents: []domain.PolicyDocument{document(statement(domain.ALLOW, domain.FlagDelete, "project/*/environment/staging"))}}, domain.FlagDelete, production, domain.ErrForbidden},
		{"no documents", domain.Access{}, domain.ProjectRead, "project/k5", domain.ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := decide(tt.access, tt.action, tt.resource)
			if !errors.Is(err, tt.want) {
				t.Fatalf("decide = %v, want %v", err, tt.want)
			}
			if err != nil && !strings.Contains(err.Error(), tt.action) {
				t.Fatalf("decide = %v, want the error to name %s", err, tt.action)
			}
		})
	}
}

func TestJudge_Reasons(t *testing.T) {
	production := "project/k5/environment/production"
	denyProduction := statement(domain.DENY, domain.FlagUpdate, "project/*/environment/production")
	allowStaging := statement(domain.ALLOW, domain.FlagDelete, "project/*/environment/staging")
	allowFlags := statement(domain.ALLOW, "flag:*", "project/*")
	tests := []struct {
		name      string
		access    domain.Access
		action    string
		reason    string
		statement *domain.Statement
	}{
		{"owner", domain.Access{Owner: true}, domain.ProjectDelete, "owner", nil},
		{"owner-only action", domain.Access{Documents: []domain.PolicyDocument{fullDocument()}}, domain.RoleManage, "action not in catalog", nil},
		{"deny", domain.Access{Documents: []domain.PolicyDocument{editorDocument(), document(denyProduction)}}, domain.FlagUpdate, "matched DENY", &denyProduction},
		{"no allow", domain.Access{Documents: []domain.PolicyDocument{document(allowStaging)}}, domain.FlagDelete, "no matching ALLOW", nil},
		{"allow", domain.Access{Documents: []domain.PolicyDocument{document(denyProduction), document(allowFlags)}}, domain.FlagDelete, "matched ALLOW", &allowFlags},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason, statement, _ := judge(tt.access, tt.action, production)
			if reason != tt.reason || !reflect.DeepEqual(statement, tt.statement) {
				t.Fatalf("judge = %q, %+v, want %q, %+v", reason, statement, tt.reason, tt.statement)
			}
		})
	}
}

func TestDecide_UnsupportedSchema(t *testing.T) {
	access := domain.Access{Documents: []domain.PolicyDocument{fullDocument(), {Schema: "v2", Statements: fullDocument().Statements}}}
	err := decide(access, domain.ProjectRead, "project/k5")
	if err == nil || errors.Is(err, domain.ErrForbidden) || errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("decide = %v, want an internal error", err)
	}
}

type policyFixture struct {
	svc      *PolicyDomainService
	policies *fakePolicies
}

func newPolicyFixture() policyFixture {
	f := policyFixture{policies: builtInPolicies()}
	f.policies.policies = append(f.policies.policies,
		domain.Policy{Id: 10, ProjectId: new(uint64(5)), Name: "Release", Document: editorDocument(), Version: 2},
		domain.Policy{Id: 11, ProjectId: new(uint64(6)), Name: "Other", Document: viewerDocument(), Version: 1},
	)
	f.svc = NewPolicyDomainService(f.policies)
	f.svc.now = func() time.Time { return now }
	return f
}

func TestListPolicies(t *testing.T) {
	f := newPolicyFixture()
	policies, err := f.svc.List(context.Background(), domain.ListPoliciesQuery{ProjectId: 5})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	var ids []uint64
	for _, policy := range policies.Items {
		ids = append(ids, policy.Id)
	}
	if !slices.Equal(ids, []uint64{1, 2, 3, 10}) {
		t.Fatalf("policies = %v, want the built-ins and project 5's", ids)
	}
}

func TestCreatePolicy(t *testing.T) {
	f := newPolicyFixture()
	body := document(statement(domain.DENY, domain.FlagDelete, "project/k5/environment/production"))
	command := domain.CreatePolicyCommand{UserId: 3, ProjectId: 5, ProjectKey: "k5", Name: " Freeze ", Description: new("No deletes"), Document: body}

	policy, err := f.svc.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	want := domain.Policy{Id: policy.Id, ProjectId: new(uint64(5)), Name: "Freeze", Description: new("No deletes"), Document: body, Version: 1, CreatedBy: new(uint64(3)), CreatedAt: now}
	if !reflect.DeepEqual(policy, want) {
		t.Fatalf("policy = %+v, want %+v", policy, want)
	}

	other := command
	other.Name = "Other"
	if _, err := f.svc.Create(context.Background(), other); err != nil {
		t.Fatalf("Create with another project's policy name: %v", err)
	}
}

func TestCreatePolicy_Rejected(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		document domain.PolicyDocument
		want     error
	}{
		{"blank name", "  ", viewerDocument(), domain.ErrInvalidInput},
		{"invalid document", "Freeze", document(), domain.ErrInvalidInput},
		{"another project's resource", "Freeze", document(statement(domain.ALLOW, domain.FlagUpdate, "project/k6")), domain.ErrInvalidInput},
		{"a built-in's name", "full ACCESS", viewerDocument(), domain.ErrPolicyNameTaken},
		{"a project policy's name", "release", viewerDocument(), domain.ErrPolicyNameTaken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newPolicyFixture()
			before := len(f.policies.policies)
			command := domain.CreatePolicyCommand{UserId: 3, ProjectId: 5, ProjectKey: "k5", Name: tt.input, Document: tt.document}
			if _, err := f.svc.Create(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.policies.policies) != before {
				t.Fatalf("stored %d policies, want %d", len(f.policies.policies), before)
			}
		})
	}
}

func TestUpdatePolicy(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"rename", "Release train"},
		{"keep the name", "Release"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newPolicyFixture()
			command := domain.UpdatePolicyCommand{UserId: 4, ProjectId: 5, ProjectKey: "k5", PolicyId: 10, Version: 2, Name: tt.input, Document: viewerDocument()}

			policy, err := f.svc.Update(context.Background(), command)
			if err != nil {
				t.Fatalf("Update: %v", err)
			}
			if policy.Name != tt.input || policy.Version != 3 || *policy.UpdatedBy != 4 || !reflect.DeepEqual(policy.Document, viewerDocument()) {
				t.Fatalf("policy = %+v, want %q at version 3 with the viewer document, updated by user 4", policy, tt.input)
			}
		})
	}
}

func TestUpdatePolicy_Rejected(t *testing.T) {
	tests := []struct {
		name             string
		policyId         uint64
		version          uint64
		input            string
		document         domain.PolicyDocument
		concurrentUpdate bool
		want             error
	}{
		{"built-in", 1, 1, "Full access", fullDocument(), false, domain.ErrForbidden},
		{"another project's", 11, 1, "Other", viewerDocument(), false, domain.ErrNotFound},
		{"unknown", 99, 1, "Gone", viewerDocument(), false, domain.ErrNotFound},
		{"stale version", 10, 1, "Release", viewerDocument(), false, domain.ErrPolicyChanged},
		{"changed while saving", 10, 2, "Release", viewerDocument(), true, domain.ErrPolicyChanged},
		{"a built-in's name", 10, 2, "Viewer Access", viewerDocument(), false, domain.ErrPolicyNameTaken},
		{"invalid document", 10, 2, "Release", document(statement(domain.ALLOW, domain.RoleManage, "*")), false, domain.ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newPolicyFixture()
			f.policies.concurrentUpdate = tt.concurrentUpdate
			before := slices.Clone(f.policies.policies)
			command := domain.UpdatePolicyCommand{UserId: 4, ProjectId: 5, ProjectKey: "k5", PolicyId: tt.policyId, Version: tt.version, Name: tt.input, Document: tt.document}
			if _, err := f.svc.Update(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if !reflect.DeepEqual(f.policies.policies, before) {
				t.Fatalf("policies = %+v, want them unchanged", f.policies.policies)
			}
		})
	}
}

func TestDeletePolicy(t *testing.T) {
	f := newPolicyFixture()
	deleted, err := f.svc.Delete(context.Background(), domain.DeletePolicyCommand{UserId: 3, ProjectId: 5, PolicyId: 10})
	if err != nil || deleted.Id != 10 || deleted.Name != "Release" {
		t.Fatalf("Delete = %+v, %v, want policy 10", deleted, err)
	}
	if want := [][3]uint64{{5, 10, 3}}; !slices.Equal(f.policies.deleted, want) {
		t.Fatalf("deleted = %v, want %v", f.policies.deleted, want)
	}

	tests := []struct {
		policyId uint64
		inUse    bool
		want     error
	}{
		{10, true, domain.ErrPolicyInUse},
		{1, false, domain.ErrForbidden},
		{11, false, domain.ErrNotFound},
	}
	for _, tt := range tests {
		f.policies.inUse = map[uint64]bool{tt.policyId: tt.inUse}
		_, err := f.svc.Delete(context.Background(), domain.DeletePolicyCommand{UserId: 3, ProjectId: 5, PolicyId: tt.policyId})
		if !errors.Is(err, tt.want) {
			t.Fatalf("Delete policy %d err = %v, want %v", tt.policyId, err, tt.want)
		}
	}
	if len(f.policies.deleted) != 1 {
		t.Fatalf("deleted = %v, want only policy 10", f.policies.deleted)
	}
}
