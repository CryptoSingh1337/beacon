package service

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeContextAttributes struct {
	attributes      map[uint64]domain.ContextAttribute
	nextId          uint64
	updateErr       error
	deletedProjects []uint64
}

func (f *fakeContextAttributes) Create(_ context.Context, attribute domain.ContextAttribute) (domain.ContextAttribute, error) {
	for _, stored := range f.attributes {
		if !stored.IsDeleted && stored.ProjectId == attribute.ProjectId && stored.Path == attribute.Path {
			return domain.ContextAttribute{}, domain.ErrAttributePathTaken
		}
	}
	f.nextId++
	attribute.Id = f.nextId
	f.attributes[attribute.Id] = attribute
	return attribute, nil
}

func (f *fakeContextAttributes) FindByProject(_ context.Context, projectId uint64) ([]domain.ContextAttribute, error) {
	attributes := []domain.ContextAttribute{}
	for _, stored := range f.attributes {
		if !stored.IsDeleted && stored.ProjectId == projectId {
			attributes = append(attributes, stored)
		}
	}
	slices.SortFunc(attributes, func(a, b domain.ContextAttribute) int { return cmp.Compare(a.Path, b.Path) })
	return attributes, nil
}

func (f *fakeContextAttributes) FindPageByProject(ctx context.Context, projectId uint64, _ domain.PageRequest) (domain.Page[domain.ContextAttribute], error) {
	attributes, err := f.FindByProject(ctx, projectId)
	return domain.Page[domain.ContextAttribute]{Items: attributes}, err
}

func (f *fakeContextAttributes) FindById(_ context.Context, projectId uint64, id uint64) (domain.ContextAttribute, error) {
	stored, ok := f.attributes[id]
	if !ok || stored.IsDeleted || stored.ProjectId != projectId {
		return domain.ContextAttribute{}, domain.ErrNotFound
	}
	return stored, nil
}

func (f *fakeContextAttributes) FindByPath(_ context.Context, projectId uint64, path string) (domain.ContextAttribute, error) {
	for _, stored := range f.attributes {
		if !stored.IsDeleted && stored.ProjectId == projectId && stored.Path == path {
			return stored, nil
		}
	}
	return domain.ContextAttribute{}, domain.ErrNotFound
}

func (f *fakeContextAttributes) Update(ctx context.Context, attribute domain.ContextAttribute) (domain.ContextAttribute, error) {
	if f.updateErr != nil {
		return domain.ContextAttribute{}, f.updateErr
	}
	stored, err := f.FindById(ctx, attribute.ProjectId, attribute.Id)
	if err != nil || stored.Version != attribute.Version {
		return domain.ContextAttribute{}, domain.ErrNotFound
	}
	stored.Type, stored.Description, stored.AllowedValues = attribute.Type, attribute.Description, attribute.AllowedValues
	stored.Identifier, stored.UpdatedBy = attribute.Identifier, attribute.UpdatedBy
	stored.Version++
	f.attributes[stored.Id] = stored
	return stored, nil
}

func (f *fakeContextAttributes) Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.ContextAttribute, error) {
	stored, err := f.FindById(ctx, projectId, id)
	if err != nil {
		return domain.ContextAttribute{}, err
	}
	stored.IsDeleted, stored.UpdatedBy = true, &deletedBy
	f.attributes[id] = stored
	return stored, nil
}

func (f *fakeContextAttributes) DeleteByProject(_ context.Context, projectId uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectId)
	return nil
}

type contextAttributeFixture struct {
	svc          *ContextAttributeDomainService
	attributes   *fakeContextAttributes
	projects     *fakeProjects
	environments *fakeEnvironments
	flags        *fakeFlags
	segments     *fakeSegments
	engine       *fakeEngine
}

func newContextAttributeFixture() contextAttributeFixture {
	f := contextAttributeFixture{
		attributes:   &fakeContextAttributes{attributes: map[uint64]domain.ContextAttribute{}},
		projects:     &fakeProjects{projects: map[uint64]domain.Project{5: {Id: 5, Key: "checkout"}}},
		environments: &fakeEnvironments{environments: map[uint64]domain.Environment{}},
		flags:        &fakeFlags{flags: map[uint64]domain.Flag{}},
		segments:     segmentsOf(),
		engine:       &fakeEngine{attributes: map[string][]domain.RuleAttribute{}},
	}
	f.svc = NewContextAttributeDomainService(f.attributes, f.projects, f.environments, f.flags, f.segments, f.engine)
	f.svc.now = func() time.Time { return now }
	return f
}

func (f contextAttributeFixture) declare(path string, attributeType domain.ContextAttributeType, allowedValues ...string) domain.ContextAttribute {
	attribute, _ := f.attributes.Create(context.Background(), domain.ContextAttribute{ProjectId: 5, Path: path, Type: attributeType, AllowedValues: allowedValues, Version: 1})
	return attribute
}

func (f contextAttributeFixture) segment(projectId uint64, key string, expression string, used ...domain.RuleAttribute) domain.Segment {
	f.engine.attributes[expression] = used
	segment, _ := f.segments.Create(context.Background(), domain.Segment{ProjectId: projectId, Key: key, Name: key, Expression: expression, Version: 1})
	return segment
}

func createAttributeCommand(path string, attributeType domain.ContextAttributeType) domain.CreateContextAttributeCommand {
	return domain.CreateContextAttributeCommand{UserId: 3, ProjectId: 5, Path: path, Type: attributeType}
}

func TestCreateContextAttribute(t *testing.T) {
	f := newContextAttributeFixture()
	command := createAttributeCommand("Rider.city", domain.AttributeString)
	command.Description, command.AllowedValues, command.Identifier = new("Where the ride starts"), []string{"BLR", "DEL"}, true

	attribute, err := f.svc.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	want := domain.ContextAttribute{Id: 1, ProjectId: 5, Path: "Rider.city", Type: domain.AttributeString, Description: command.Description,
		AllowedValues: []string{"BLR", "DEL"}, Identifier: true, Version: 1, CreatedBy: 3, CreatedAt: now}
	if !reflect.DeepEqual(attribute, want) {
		t.Fatalf("attribute = %+v, want %+v", attribute, want)
	}
	if !slices.Equal(f.projects.locked, []uint64{5}) {
		t.Fatalf("locked projects = %v, want [5]", f.projects.locked)
	}

	command = createAttributeCommand("Rider.index", domain.AttributeNumberList)
	command.AllowedValues = []string{}
	attribute, err = f.svc.Create(context.Background(), command)
	if err != nil || attribute.AllowedValues != nil {
		t.Fatalf("Create = %+v, %v, want a part starting with a reserved word allowed and no allowed values", attribute, err)
	}

	attribute, err = f.svc.Create(context.Background(), createAttributeCommand("Rider.active", domain.AttributeBoolean))
	if err != nil || attribute.Type != domain.AttributeBoolean {
		t.Fatalf("Create = %+v, %v, want a BOOLEAN attribute", attribute, err)
	}
}

func TestCreateContextAttribute_Invalid(t *testing.T) {
	withAllowed := func(attributeType domain.ContextAttributeType, values ...string) domain.CreateContextAttributeCommand {
		command := createAttributeCommand("Rider.city", attributeType)
		command.AllowedValues = values
		return command
	}
	identifier := createAttributeCommand("Rider.tags", domain.AttributeStringList)
	identifier.Identifier = true
	booleanIdentifier := createAttributeCommand("Rider.active", domain.AttributeBoolean)
	booleanIdentifier.Identifier = true
	tooMany := make([]string, maxAllowedValues+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprint(i)
	}
	tests := []struct {
		name    string
		command domain.CreateContextAttributeCommand
	}{
		{"empty path", createAttributeCommand("", domain.AttributeString)},
		{"part starts with a digit", createAttributeCommand("Rider.1city", domain.AttributeString)},
		{"empty part", createAttributeCommand("Rider..city", domain.AttributeString)},
		{"dash", createAttributeCommand("Rider.home-city", domain.AttributeString)},
		{"trailing dot", createAttributeCommand("Rider.", domain.AttributeString)},
		{"long path", createAttributeCommand("R"+strings.Repeat("a", maxPathLength), domain.AttributeString)},
		{"reserved word", createAttributeCommand("in", domain.AttributeString)},
		{"reserved word true", createAttributeCommand("true", domain.AttributeBoolean)},
		{"reserved word false", createAttributeCommand("false", domain.AttributeBoolean)},
		{"reserved word as a later part", createAttributeCommand("Rider.in", domain.AttributeString)},
		{"reserved word segment", createAttributeCommand("Rider.segment", domain.AttributeString)},
		{"reserved word as a first part", createAttributeCommand("true.city", domain.AttributeString)},
		{"unknown type", createAttributeCommand("Rider.city", "DATE")},
		{"list identifier", identifier},
		{"boolean identifier", booleanIdentifier},
		{"allowed values on a number", withAllowed(domain.AttributeNumber, "1")},
		{"allowed values on a boolean", withAllowed(domain.AttributeBoolean, "true")},
		{"empty allowed value", withAllowed(domain.AttributeString, "BLR", "")},
		{"long allowed value", withAllowed(domain.AttributeString, strings.Repeat("x", maxAllowedValueLength+1))},
		{"repeated allowed value", withAllowed(domain.AttributeStringList, "vip", "vip")},
		{"too many allowed values", withAllowed(domain.AttributeString, tooMany...)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newContextAttributeFixture()
			if _, err := f.svc.Create(context.Background(), tt.command); !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidInput)
			}
			if len(f.attributes.attributes) != 0 {
				t.Fatalf("attributes = %+v, want none", f.attributes.attributes)
			}
		})
	}
}

func TestCreateContextAttribute_DeclaredPaths(t *testing.T) {
	tests := []struct {
		path string
		want error
	}{
		{"Rider.city", domain.ErrAttributePathTaken},
		{"Rider", domain.ErrAttributePathConflict},
		{"Rider.city.name", domain.ErrAttributePathConflict},
		{"Rider.cityCode", nil},
		{"rider.city", nil},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			f := newContextAttributeFixture()
			f.declare("Rider.city", domain.AttributeString)
			if _, err := f.svc.Create(context.Background(), createAttributeCommand(tt.path, domain.AttributeString)); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestCreateContextAttribute_Limits(t *testing.T) {
	f := newContextAttributeFixture()
	for i := range maxContextAttributes {
		f.declare(fmt.Sprintf("Rider.a%d", i), domain.AttributeString)
	}
	if _, err := f.svc.Create(context.Background(), createAttributeCommand("Rider.city", domain.AttributeString)); !errors.Is(err, domain.ErrTooManyAttributes) {
		t.Fatalf("err = %v, want %v", err, domain.ErrTooManyAttributes)
	}

	command := createAttributeCommand("Rider.city", domain.AttributeString)
	command.ProjectId = 9
	if _, err := f.svc.Create(context.Background(), command); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing project err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestImportContextAttributes(t *testing.T) {
	f := newContextAttributeFixture()
	f.declare("Rider.plan", domain.AttributeString)
	f.declare("Device", domain.AttributeString)
	sample := map[string]any{
		"Rider": map[string]any{
			"city":      "BLR",
			"age":       40.0,
			"active":    true,
			"phone":     nil,
			"tags":      []any{"vip", "new"},
			"slots":     []any{9.0, 18.0},
			"empty":     []any{},
			"mixed":     []any{"a", 1.0},
			"orders":    []any{map[string]any{"id": 1.0}},
			"plan":      "pro",
			"home-city": "BLR",
			"of":        "x",
			"address":   map[string]any{"pincode": "560001"},
		},
		"Device": map[string]any{"os": "android"},
		"in":     "x",
		"false":  true,
	}

	result, err := f.svc.Import(context.Background(), domain.ImportContextAttributesCommand{UserId: 3, ProjectId: 5, Sample: sample})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	added := map[string]domain.ContextAttributeType{}
	var addedPaths []string
	for _, attribute := range result.Added {
		added[attribute.Path] = attribute.Type
		addedPaths = append(addedPaths, attribute.Path)
		if attribute.CreatedBy != 3 || attribute.Version != 1 || !attribute.CreatedAt.Equal(now) {
			t.Fatalf("added = %+v, want created by user 3 at version 1", attribute)
		}
	}
	wantAdded := map[string]domain.ContextAttributeType{
		"Rider.active":          domain.AttributeBoolean,
		"Rider.address.pincode": domain.AttributeString,
		"Rider.age":             domain.AttributeNumber,
		"Rider.city":            domain.AttributeString,
		"Rider.slots":           domain.AttributeNumberList,
		"Rider.tags":            domain.AttributeStringList,
	}
	if !maps.Equal(added, wantAdded) || !slices.IsSorted(addedPaths) {
		t.Fatalf("added = %v in order %v, want %v sorted by path", added, addedPaths, wantAdded)
	}
	skipped := map[string]string{}
	for _, attribute := range result.Skipped {
		skipped[attribute.Path] = attribute.Reason
	}
	wantSkipped := []string{"Device.os", "Rider.empty", "Rider.home-city", "Rider.mixed", "Rider.of", "Rider.orders", "Rider.phone", "Rider.plan", "false", "in"}
	if !slices.Equal(slices.Sorted(maps.Keys(skipped)), wantSkipped) {
		t.Fatalf("skipped = %v, want %v", skipped, wantSkipped)
	}
	if skipped["Rider.plan"] != domain.ErrAttributePathTaken.Error() || !strings.Contains(skipped["Device.os"], "Device") ||
		!strings.Contains(skipped["in"], "reserved") || !strings.Contains(skipped["false"], "reserved") || !strings.Contains(skipped["Rider.of"], `reserved word "of"`) {
		t.Fatalf("skipped reasons = %v, want each to say why", skipped)
	}
	if !slices.Equal(f.projects.locked, []uint64{5}) {
		t.Fatalf("locked projects = %v, want [5]", f.projects.locked)
	}
}

func TestImportContextAttributes_Cap(t *testing.T) {
	f := newContextAttributeFixture()
	for i := range maxContextAttributes - 1 {
		f.declare(fmt.Sprintf("Rider.a%d", i), domain.AttributeString)
	}
	result, err := f.svc.Import(context.Background(), domain.ImportContextAttributesCommand{UserId: 3, ProjectId: 5, Sample: map[string]any{"Order": map[string]any{"id": "x", "total": 4.0}}})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if len(result.Added) != 1 || result.Added[0].Path != "Order.id" || len(result.Skipped) != 1 || !strings.Contains(result.Skipped[0].Reason, domain.ErrTooManyAttributes.Error()) {
		t.Fatalf("result = %+v, want Order.id added and Order.total skipped past the cap", result)
	}
}

func TestUpdateContextAttribute(t *testing.T) {
	f := newContextAttributeFixture()
	stored := f.declare("Rider.city", domain.AttributeString)
	command := domain.UpdateContextAttributeCommand{UserId: 4, ProjectId: 5, AttributeId: stored.Id, Version: 1, Type: domain.AttributeStringList,
		Description: new("Cities"), AllowedValues: []string{"BLR"}}

	updated, err := f.svc.Update(context.Background(), command)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Path != "Rider.city" || updated.Type != domain.AttributeStringList || *updated.Description != "Cities" ||
		!slices.Equal(updated.AllowedValues, []string{"BLR"}) || updated.Version != 2 || *updated.UpdatedBy != 4 {
		t.Fatalf("updated = %+v, want the new type, description and values at version 2", updated)
	}

	if _, err := f.svc.Update(context.Background(), command); !errors.Is(err, domain.ErrAttributeChanged) {
		t.Fatalf("stale version err = %v, want %v", err, domain.ErrAttributeChanged)
	}
	command.Version, command.Type = 2, "DATE"
	if _, err := f.svc.Update(context.Background(), command); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("invalid type err = %v, want %v", err, domain.ErrInvalidInput)
	}
	command.Type = domain.AttributeString
	f.attributes.updateErr = domain.ErrNotFound
	if _, err := f.svc.Update(context.Background(), command); !errors.Is(err, domain.ErrAttributeChanged) {
		t.Fatalf("concurrent update err = %v, want %v", err, domain.ErrAttributeChanged)
	}
	command.AttributeId = 99
	if _, err := f.svc.Update(context.Background(), command); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing attribute err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestDeleteContextAttribute(t *testing.T) {
	f := newContextAttributeFixture()
	stored := f.declare("Rider.city", domain.AttributeString)
	command := domain.DeleteContextAttributeCommand{UserId: 4, ProjectId: 5, AttributeId: stored.Id}

	deleted, err := f.svc.Delete(context.Background(), command)
	if err != nil || !f.attributes.attributes[stored.Id].IsDeleted || deleted.Path != "Rider.city" {
		t.Fatalf("Delete = %+v, %v, attribute = %+v, want Rider.city deleted", deleted, err, f.attributes.attributes[stored.Id])
	}
	if _, err := f.svc.Delete(context.Background(), command); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Delete = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestListContextAttributeFlags(t *testing.T) {
	f := newContextAttributeFixture()
	attribute := f.declare("Rider.city", domain.AttributeString)
	f.environments.environments = map[uint64]domain.Environment{
		1: {Id: 1, ProjectId: 5, Key: "staging"},
		2: {Id: 2, ProjectId: 5, Key: "production"},
	}
	uses, near, broken := `Rider.city == "BLR"`, `Rider.cityCode == "BLR"`, `Rider.city >`
	f.engine.attributes[uses] = []domain.RuleAttribute{{Path: "Rider.city", Type: domain.AttributeString}}
	f.engine.attributes[near] = []domain.RuleAttribute{{Path: "Rider.cityCode", Type: domain.AttributeString}}
	f.flags.flags = map[uint64]domain.Flag{
		1: {Id: 1, EnvironmentId: 1, Key: "checkout", Name: "Checkout", Rules: []domain.FlagRule{{Expression: &broken}, {Expression: nil}, {Expression: &uses}}},
		2: {Id: 2, EnvironmentId: 1, Key: "codes", Name: "Codes", Rules: []domain.FlagRule{{Expression: &near}}},
		3: {Id: 3, EnvironmentId: 2, Key: "checkout", Name: "Checkout", Rules: []domain.FlagRule{{Expression: &uses}}},
	}
	access := domain.Access{ProjectId: 5, ProjectKey: "checkout", Documents: []domain.PolicyDocument{
		viewerDocument(), document(statement(domain.DENY, domain.EnvironmentRead, "project/checkout/environment/production")),
	}}

	got, err := f.svc.ListFlags(context.Background(), domain.ListContextAttributeFlagsQuery{Access: access, AttributeId: attribute.Id, Page: domain.PageRequest{Limit: 50}})
	if err != nil {
		t.Fatalf("ListFlags: %v", err)
	}
	want := []domain.FlagRef{{Id: 1, Key: "checkout", Name: "Checkout", EnvironmentId: 1, EnvironmentKey: "staging"}}
	if !reflect.DeepEqual(got.Items, want) || got.NextCursor != nil || !slices.Equal(f.flags.searched, []uint64{1}) {
		t.Fatalf("ListFlags = %+v searching %v, want %+v from staging only", got, f.flags.searched, want)
	}

	got, err = f.svc.ListFlags(context.Background(), domain.ListContextAttributeFlagsQuery{Access: access, AttributeId: attribute.Id, Page: domain.PageRequest{Limit: 1}})
	if err != nil || len(got.Items) != 1 || got.NextCursor == nil || *got.NextCursor != 1 {
		t.Fatalf("first page = %+v, %v, want flag 1 and a cursor", got, err)
	}
	got, err = f.svc.ListFlags(context.Background(), domain.ListContextAttributeFlagsQuery{Access: access, AttributeId: attribute.Id, Page: domain.PageRequest{Cursor: 1, Limit: 1}})
	if err != nil || len(got.Items) != 0 || got.NextCursor != nil {
		t.Fatalf("second page = %+v, %v, want flag 2 dropped and no cursor", got, err)
	}

	f.flags.searched = nil
	denied := domain.Access{ProjectId: 5, ProjectKey: "checkout", Documents: []domain.PolicyDocument{document(statement(domain.ALLOW, domain.ProjectRead, "project/checkout"))}}
	got, err = f.svc.ListFlags(context.Background(), domain.ListContextAttributeFlagsQuery{Access: denied, AttributeId: attribute.Id, Page: domain.PageRequest{Limit: 50}})
	if err != nil || len(got.Items) != 0 || got.NextCursor != nil || f.flags.searched != nil {
		t.Fatalf("ListFlags = %+v, %v, searched %v, want an empty page without a search", got, err, f.flags.searched)
	}

	if _, err := f.svc.ListFlags(context.Background(), domain.ListContextAttributeFlagsQuery{Access: access, AttributeId: 99, Page: domain.PageRequest{Limit: 50}}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing attribute err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestCheckRules(t *testing.T) {
	f := newContextAttributeFixture()
	f.declare("Rider.city", domain.AttributeString, "BLR", "DEL")
	f.declare("Rider.age", domain.AttributeNumber)
	f.declare("Rider.tags", domain.AttributeStringList)
	f.declare("Rider.active", domain.AttributeBoolean)
	uses := func(expression string, used ...domain.RuleAttribute) string {
		f.engine.attributes[expression] = used
		return expression
	}
	city := func(attributeType domain.ContextAttributeType, values ...any) domain.RuleAttribute {
		return domain.RuleAttribute{Path: "Rider.city", Type: attributeType, Values: values}
	}

	expressions := []string{
		uses(`fits`, city(domain.AttributeString, "BLR"), domain.RuleAttribute{Path: "Rider.age", Type: domain.AttributeNumber, Values: []any{20.0}}),
		uses(`unknown`, domain.RuleAttribute{Path: "Rider.plan", Type: domain.AttributeString, Values: []any{"pro"}}),
		uses(`wrong type`, city(domain.AttributeNumber, 3.0)),
		uses(`unexpected`, city(domain.AttributeString, "BLR", "MUM", "MUM"), city(domain.AttributeString, "MUM")),
		uses(`boolean`, domain.RuleAttribute{Path: "Rider.active", Type: domain.AttributeBoolean, Values: []any{true}}),
		uses(`boolean on a string`, city(domain.AttributeBoolean, true)),
		uses(`string on a boolean`, domain.RuleAttribute{Path: "Rider.active", Type: domain.AttributeString, Values: []any{"true"}}),
		"  ",
		`Rider.age >`,
	}
	checks, err := f.svc.Check(context.Background(), domain.CheckRulesQuery{ProjectId: 5, Expressions: expressions})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	want := [][]domain.RuleWarning{
		{},
		{{Code: domain.RuleWarningUnknownAttribute, Path: "Rider.plan", Message: "Rider.plan isn't a declared attribute"}},
		{{Code: domain.RuleWarningWrongType, Path: "Rider.city", Message: "Rider.city is a STRING, but the rule compares it as a NUMBER"}},
		{{Code: domain.RuleWarningUnexpectedValue, Path: "Rider.city", Message: `"MUM" isn't an allowed value of Rider.city`}},
		{},
		{{Code: domain.RuleWarningWrongType, Path: "Rider.city", Message: "Rider.city is a STRING, but the rule compares it as a BOOLEAN"}},
		{{Code: domain.RuleWarningWrongType, Path: "Rider.active", Message: "Rider.active is a BOOLEAN, but the rule compares it as a STRING"}},
		{},
		{},
	}
	if len(checks) != len(want) {
		t.Fatalf("checks = %+v, want %d", checks, len(want))
	}
	for i, check := range checks {
		if !reflect.DeepEqual(check.Warnings, want[i]) {
			t.Fatalf("check %d warnings = %+v, want %+v", i+1, check.Warnings, want[i])
		}
		if wantErr := i == len(checks)-1; (check.Err != nil) != wantErr || (wantErr && !errors.Is(check.Err, domain.ErrInvalidRule)) {
			t.Fatalf("check %d err = %v, want an error only for the malformed rule", i+1, check.Err)
		}
	}

	for _, count := range []int{0, maxFlagRules + 1} {
		if _, err := f.svc.Check(context.Background(), domain.CheckRulesQuery{ProjectId: 5, Expressions: make([]string, count)}); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("%d expressions err = %v, want %v", count, err, domain.ErrInvalidInput)
		}
	}
}

func TestListContextAttributeFlags_Rollouts(t *testing.T) {
	f := newContextAttributeFixture()
	attribute := f.declare("Rider.id", domain.AttributeString)
	f.environments.environments = map[uint64]domain.Environment{1: {Id: 1, ProjectId: 5, Key: "staging"}}
	split := func(path string) *domain.FlagRollout {
		return &domain.FlagRollout{Type: domain.PERCENTAGE, Config: domain.RolloutConfig{Schema: "v1", Attribute: path, Percentage: new(25.0)}}
	}
	f.flags.flags = map[uint64]domain.Flag{
		1: {Id: 1, EnvironmentId: 1, Key: "checkout", Name: "Checkout", Rollout: split("Rider.id")},
		2: {Id: 2, EnvironmentId: 1, Key: "fares", Name: "Fares", Rollout: split("Driver.id")},
	}
	access := domain.Access{ProjectId: 5, ProjectKey: "checkout", Owner: true}

	got, err := f.svc.ListFlags(context.Background(), domain.ListContextAttributeFlagsQuery{Access: access, AttributeId: attribute.Id, Page: domain.PageRequest{Limit: 50}})
	want := []domain.FlagRef{{Id: 1, Key: "checkout", Name: "Checkout", EnvironmentId: 1, EnvironmentKey: "staging"}}
	if err != nil || !reflect.DeepEqual(got.Items, want) {
		t.Fatalf("ListFlags = %+v, %v, want only the flag whose rollout splits by Rider.id", got, err)
	}
}

func TestListContextAttributeFlags_Segments(t *testing.T) {
	f := newContextAttributeFixture()
	attribute := f.declare("Rider.city", domain.AttributeString)
	f.environments.environments = map[uint64]domain.Environment{1: {Id: 1, ProjectId: 5, Key: "staging"}}
	city := domain.RuleAttribute{Path: "Rider.city", Type: domain.AttributeString}
	for i := range domain.MaxPageLimit {
		f.segment(5, fmt.Sprintf("city-%d", i), fmt.Sprintf(`Rider.city == "c%d"`, i), city)
	}
	f.segment(5, "pune-riders", `Rider.city == "Pune"`, city)
	f.segment(5, "pune-codes", `Rider.cityCode == "PNQ"`, domain.RuleAttribute{Path: "Rider.cityCode", Type: domain.AttributeString})
	f.segment(5, "staff", `Rider.staff == true`, domain.RuleAttribute{Path: "Rider.staff", Type: domain.AttributeBoolean})
	pune, codes, staff := `in segment "pune-riders"`, `in segment "pune-codes"`, `in segment "staff"`
	f.flags.flags = map[uint64]domain.Flag{
		1: {Id: 1, EnvironmentId: 1, Key: "checkout", Name: "Checkout", Rules: []domain.FlagRule{{Expression: &pune}}},
		2: {Id: 2, EnvironmentId: 1, Key: "codes", Name: "Codes", Rules: []domain.FlagRule{{Expression: &codes}}},
		3: {Id: 3, EnvironmentId: 1, Key: "staff", Name: "Staff", Rules: []domain.FlagRule{{Expression: &staff}}},
	}
	access := domain.Access{ProjectId: 5, ProjectKey: "checkout", Owner: true}

	got, err := f.svc.ListFlags(context.Background(), domain.ListContextAttributeFlagsQuery{Access: access, AttributeId: attribute.Id, Page: domain.PageRequest{Limit: 50}})
	want := []domain.FlagRef{{Id: 1, Key: "checkout", Name: "Checkout", EnvironmentId: 1, EnvironmentKey: "staging"}}
	if err != nil || !reflect.DeepEqual(got.Items, want) || got.NextCursor != nil {
		t.Fatalf("ListFlags = %+v, %v, want only the flag using pune-riders, past the first page of segments", got, err)
	}
	if !slices.Equal(f.segments.searched, []uint64{5, 5}) {
		t.Fatalf("segments searched %v, want two pages of project 5", f.segments.searched)
	}

	f.flags.searched, f.segments.searched = nil, nil
	denied := domain.Access{ProjectId: 5, ProjectKey: "checkout", Documents: []domain.PolicyDocument{document(statement(domain.ALLOW, domain.ProjectRead, "project/checkout"))}}
	got, err = f.svc.ListFlags(context.Background(), domain.ListContextAttributeFlagsQuery{Access: denied, AttributeId: attribute.Id, Page: domain.PageRequest{Limit: 50}})
	if err != nil || len(got.Items) != 0 || f.flags.searched != nil || f.segments.searched != nil {
		t.Fatalf("ListFlags = %+v, %v, searched flags %v and segments %v, want an empty page without a search", got, err, f.flags.searched, f.segments.searched)
	}
}

func TestListContextAttributeSegments(t *testing.T) {
	f := newContextAttributeFixture()
	attribute := f.declare("Rider.city", domain.AttributeString)
	city := domain.RuleAttribute{Path: "Rider.city", Type: domain.AttributeString}
	pune := f.segment(5, "pune-riders", `Rider.city == "Pune"`, city)
	f.segment(5, "staff", `Rider.staff == true`, domain.RuleAttribute{Path: "Rider.staff", Type: domain.AttributeBoolean})
	f.segment(9, "pune-riders", `Rider.city == "Pune"`, city)
	f.segment(5, "broken", `Rider.city >`)
	f.segment(5, "pune-codes", `Rider.cityCode == "PNQ"`, domain.RuleAttribute{Path: "Rider.cityCode", Type: domain.AttributeString})
	query := func(page domain.PageRequest) domain.ListContextAttributeSegmentsQuery {
		return domain.ListContextAttributeSegmentsQuery{ProjectId: 5, AttributeId: attribute.Id, Page: page}
	}

	got, err := f.svc.ListSegments(context.Background(), query(domain.PageRequest{Limit: 50}))
	if err != nil || !reflect.DeepEqual(got.Items, []domain.Segment{pune}) || got.NextCursor != nil {
		t.Fatalf("ListSegments = %+v, %v, want only pune-riders of project 5", got, err)
	}

	got, err = f.svc.ListSegments(context.Background(), query(domain.PageRequest{Limit: 1}))
	if err != nil || !reflect.DeepEqual(got.Items, []domain.Segment{pune}) || got.NextCursor == nil || *got.NextCursor != pune.Id {
		t.Fatalf("first page = %+v, %v, want pune-riders and a cursor", got, err)
	}
	got, err = f.svc.ListSegments(context.Background(), query(domain.PageRequest{Cursor: pune.Id, Limit: 2}))
	if err != nil || len(got.Items) != 0 || got.NextCursor != nil {
		t.Fatalf("second page = %+v, %v, want broken and pune-codes dropped and no cursor", got, err)
	}

	if _, err := f.svc.ListSegments(context.Background(), domain.ListContextAttributeSegmentsQuery{ProjectId: 5, AttributeId: 99, Page: domain.PageRequest{Limit: 50}}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing attribute err = %v, want %v", err, domain.ErrNotFound)
	}
}
