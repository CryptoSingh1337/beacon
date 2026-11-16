package handlers

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubFlags struct {
	err         error
	request     *domain.ChangeRequestWithActors
	called      bool
	flags       []domain.Flag
	summaries   []domain.FlagSummary
	next        *uint64
	tags        []string
	create      domain.CreateFlagCommand
	list        domain.ListFlagsQuery
	listTags    domain.ListFlagTagsQuery
	get         domain.GetFlagQuery
	test        domain.TestFlagQuery
	result      domain.FlagTest
	update      domain.UpdateFlagCommand
	versions    []domain.FlagVersionWithAuthor
	history     domain.ListFlagVersionsQuery
	restore     domain.RestoreFlagVersionCommand
	patch       domain.PatchFlagCommand
	archive     domain.ArchiveFlagsCommand
	unarchive   domain.UnarchiveFlagsCommand
	comparisons []domain.FlagComparison
	compare     domain.CompareFlagsQuery
	promote     domain.PromoteFlagsCommand
	delete      domain.DeleteFlagCommand
}

func (s *stubFlags) CreateFlag(_ context.Context, command domain.CreateFlagCommand) (domain.Flag, *domain.ChangeRequestWithActors, error) {
	s.called, s.create = true, command
	flag, err := s.flag(9, command.EnvironmentId, command.Key, command.Rules)
	flag.Rollout = command.Rollout
	return flag, s.request, err
}

func (s *stubFlags) ListFlags(_ context.Context, query domain.ListFlagsQuery) (domain.Page[domain.FlagSummary], error) {
	s.called, s.list = true, query
	return domain.Page[domain.FlagSummary]{Items: s.summaries, NextCursor: s.next}, s.err
}

func (s *stubFlags) ListFlagTags(_ context.Context, query domain.ListFlagTagsQuery) ([]string, error) {
	s.called, s.listTags = true, query
	return s.tags, s.err
}

func (s *stubFlags) GetFlag(_ context.Context, query domain.GetFlagQuery) (domain.Flag, error) {
	s.called, s.get = true, query
	return s.flag(query.FlagId, query.EnvironmentId, "dark", []domain.FlagRule{{Id: "r1", Value: "true"}})
}

func (s *stubFlags) TestFlag(_ context.Context, query domain.TestFlagQuery) (domain.FlagTest, error) {
	s.called, s.test = true, query
	return s.result, s.err
}

func (s *stubFlags) UpdateFlag(_ context.Context, command domain.UpdateFlagCommand) (domain.Flag, *domain.ChangeRequestWithActors, error) {
	s.called, s.update = true, command
	flag, err := s.flag(command.FlagId, command.EnvironmentId, "dark", command.Rules)
	flag.Rollout = command.Rollout
	return flag, s.request, err
}

func (s *stubFlags) ListFlagVersions(_ context.Context, query domain.ListFlagVersionsQuery) (domain.Page[domain.FlagVersionWithAuthor], error) {
	s.called, s.history = true, query
	return domain.Page[domain.FlagVersionWithAuthor]{Items: s.versions, NextCursor: s.next}, s.err
}

func (s *stubFlags) RestoreFlagVersion(_ context.Context, command domain.RestoreFlagVersionCommand) (domain.Flag, *domain.ChangeRequestWithActors, error) {
	s.called, s.restore = true, command
	flag, err := s.flag(command.FlagId, command.EnvironmentId, "dark", []domain.FlagRule{{Id: "r1", Value: "true"}})
	flag.Version = command.Version + 1
	return flag, s.request, err
}

func (s *stubFlags) PatchFlag(_ context.Context, command domain.PatchFlagCommand) (domain.Flag, *domain.ChangeRequestWithActors, error) {
	s.called, s.patch = true, command
	flag, err := s.flag(command.FlagId, command.EnvironmentId, "dark", []domain.FlagRule{{Id: "r1", Value: "true"}})
	if command.Patch.Enabled != nil {
		flag.Enabled = *command.Patch.Enabled
	}
	return flag, s.request, err
}

func (s *stubFlags) ArchiveFlags(_ context.Context, command domain.ArchiveFlagsCommand) ([]domain.Flag, *domain.ChangeRequestWithActors, error) {
	s.called, s.archive = true, command
	return s.flags, s.request, s.err
}

func (s *stubFlags) UnarchiveFlags(_ context.Context, command domain.UnarchiveFlagsCommand) ([]domain.Flag, *domain.ChangeRequestWithActors, error) {
	s.called, s.unarchive = true, command
	return s.flags, s.request, s.err
}

func (s *stubFlags) CompareFlags(_ context.Context, query domain.CompareFlagsQuery) (domain.Page[domain.FlagComparison], error) {
	s.called, s.compare = true, query
	return domain.Page[domain.FlagComparison]{Items: s.comparisons, NextCursor: s.next}, s.err
}

func (s *stubFlags) PromoteFlags(_ context.Context, command domain.PromoteFlagsCommand) ([]domain.Flag, *domain.ChangeRequestWithActors, error) {
	s.called, s.promote = true, command
	if s.err != nil {
		return nil, nil, s.err
	}
	return s.flags, s.request, nil
}

func (s *stubFlags) DeleteFlag(_ context.Context, command domain.DeleteFlagCommand) (*domain.ChangeRequestWithActors, error) {
	s.called, s.delete = true, command
	return s.request, s.err
}

func (s *stubFlags) flag(id uint64, environmentId uint64, key string, rules []domain.FlagRule) (domain.Flag, error) {
	if s.err != nil {
		return domain.Flag{}, s.err
	}
	at := time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)
	return domain.Flag{Id: id, EnvironmentId: environmentId, Key: key, Name: "Dark mode", Type: domain.BOOLEAN, Tags: []string{"checkout"}, Temporary: true,
		Rules: rules, StartsAt: at, Version: 1, CreatedBy: 1, CreatedAt: at}, nil
}

func serveFlags[T any](t *testing.T, flags *stubFlags, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewFlagHandler(flags)
	e := echo.New()
	e.POST("/projects/:projectKey/environments/:environmentId/flags", h.Create, signedIn, inProject, inEnvironment)
	e.GET("/projects/:projectKey/environments/:environmentId/flags", h.List, signedIn, inProject, inEnvironment)
	e.GET("/projects/:projectKey/environments/:environmentId/flag-tags", h.ListTags, signedIn, inProject, inEnvironment)
	e.POST("/projects/:projectKey/environments/:environmentId/flags/archive", h.Archive, signedIn, inProject, inEnvironment)
	e.POST("/projects/:projectKey/environments/:environmentId/flags/unarchive", h.Unarchive, signedIn, inProject, inEnvironment)
	e.GET("/projects/:projectKey/environments/:environmentId/flags/compare", h.Compare, signedIn, inProject, inEnvironment, withAccess(checkoutAccess))
	e.POST("/projects/:projectKey/environments/:environmentId/flags/promote", h.Promote, signedIn, inProject, inEnvironment, withAccess(checkoutAccess))
	e.GET("/projects/:projectKey/environments/:environmentId/flags/:flagId", h.Get, signedIn, inProject, inEnvironment)
	e.POST("/projects/:projectKey/environments/:environmentId/flags/:flagId/test", h.Test, signedIn, inProject, inEnvironment)
	e.PUT("/projects/:projectKey/environments/:environmentId/flags/:flagId", h.Update, signedIn, inProject, inEnvironment)
	e.GET("/projects/:projectKey/environments/:environmentId/flags/:flagId/versions", h.ListVersions, signedIn, inProject, inEnvironment)
	e.POST("/projects/:projectKey/environments/:environmentId/flags/:flagId/versions/:version/restore", h.RestoreVersion, signedIn, inProject, inEnvironment)
	e.PATCH("/projects/:projectKey/environments/:environmentId/flags/:flagId", h.Patch, signedIn, inProject, inEnvironment)
	e.DELETE("/projects/:projectKey/environments/:environmentId/flags/:flagId", h.Delete, signedIn, inProject, inEnvironment)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func TestCreateFlag(t *testing.T) {
	flags := &stubFlags{}
	body := `{"key": "dark", "name": "Dark mode", "type": "JSON", "enabled": true, "ends_at": "2027-01-01T00:00:00Z",
		"tags": ["pricing", "checkout"], "temporary": false,
		"rules": [{"expression": "Rider.age > 20", "value": {"theme": "dark"}}, {"value": {"theme": "light"}}]}`
	status, _, res := serveFlags[map[string]any](t, flags, http.MethodPost, "/projects/checkout/environments/4/flags", body)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	got := flags.create
	if got.UserId != 1 || got.EnvironmentId != 4 || got.Key != "dark" || got.Type != domain.JSON || !got.Enabled {
		t.Fatalf("command = %+v", got)
	}
	if !reflect.DeepEqual(got.Tags, []string{"pricing", "checkout"}) || got.Temporary == nil || *got.Temporary {
		t.Fatalf("command = %+v, want the tags as sent and permanent", got)
	}
	if !reflect.DeepEqual(res.Data["tags"], []any{"checkout"}) || res.Data["temporary"] != true {
		t.Fatalf("data = %v, want the flag's tags and mark", res.Data)
	}
	if archivedAt, ok := res.Data["archived_at"]; !ok || archivedAt != nil {
		t.Fatalf("data = %v, want archived_at null", res.Data)
	}
	if len(got.Rules) != 2 || *got.Rules[0].Expression != "Rider.age > 20" || got.Rules[0].Value != `{"theme": "dark"}` || got.Rules[1].Expression != nil || got.Rules[1].Id != "" {
		t.Fatalf("rules = %+v, want both rules with their raw values", got.Rules)
	}
	if got.StartsAt != nil || !got.EndsAt.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("command = %+v, want no start and the given end", got)
	}
	rules, _ := res.Data["rules"].([]any)
	first, _ := rules[0].(map[string]any)
	last, _ := rules[1].(map[string]any)
	value, _ := first["value"].(map[string]any)
	if res.Data["id"] != float64(9) || res.Data["environment_id"] != float64(4) || res.Data["key"] != "dark" || value["theme"] != "dark" {
		t.Fatalf("data = %v, want the flag with its rule values as JSON", res.Data)
	}
	if expression, ok := last["expression"]; !ok || expression != nil || first["expression"] != "Rider.age > 20" {
		t.Fatalf("rules = %v, want the catch-all's expression as null", rules)
	}

	bare := &stubFlags{}
	_, raw, _ := serveFlags[map[string]any](t, bare, http.MethodPost, "/projects/checkout/environments/4/flags", `{"key": "dark", "name": "Dark mode", "type": "BOOLEAN"}`)
	if !strings.Contains(raw, `"rules":[]`) {
		t.Fatalf("body = %s, want an empty rules list", raw)
	}
	if bare.create.Tags != nil || bare.create.Temporary != nil {
		t.Fatalf("command = %+v, want no tags and no mark", bare.create)
	}
}

func TestListFlags(t *testing.T) {
	next := uint64(9)
	percentage := 25.0
	rollout := &domain.FlagRollout{Type: domain.PERCENTAGE, Config: domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id", Percentage: &percentage}}
	summary := domain.FlagSummary{Id: 9, EnvironmentId: 4, Key: "dark", Name: "Dark", Type: domain.NUMBER, Tags: []string{"web"}, Temporary: true, Rollout: rollout}
	flags := &stubFlags{summaries: []domain.FlagSummary{summary}, next: &next}
	status, _, res := serveFlags[page](t, flags, http.MethodGet, "/projects/checkout/environments/4/flags", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if !reflect.DeepEqual(flags.list, domain.ListFlagsQuery{EnvironmentId: 4, Page: domain.PageRequest{Limit: 50}}) || len(res.Data.Items) != 1 || res.Data.Items[0]["key"] != "dark" {
		t.Fatalf("query = %+v, data = %v", flags.list, res.Data)
	}
	item := res.Data.Items[0]
	want := []string{"archived_at", "description", "enabled", "ends_at", "environment_id", "id", "key", "name", "rollout", "starts_at", "tags", "temporary", "type"}
	if got := slices.Sorted(maps.Keys(item)); !slices.Equal(got, want) {
		t.Fatalf("item fields = %v, want %v without rules, version or timestamps", got, want)
	}
	if config, _ := item["rollout"].(map[string]any)["config"].(map[string]any); config["percentage"] != 25.0 || !reflect.DeepEqual(item["tags"], []any{"web"}) {
		t.Fatalf("item = %v, want its rollout and tags", item)
	}
	if res.Data.NextCursor == nil || *res.Data.NextCursor != 9 {
		t.Fatalf("next_cursor = %v, want 9", res.Data.NextCursor)
	}

	_, body, _ := serveFlags[page](t, &stubFlags{}, http.MethodGet, "/projects/checkout/environments/4/flags", "")
	if !strings.Contains(body, `"data":{"items":[],"next_cursor":null}`) {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestListFlags_Filter(t *testing.T) {
	tests := []struct {
		query string
		want  domain.FlagFilter
	}{
		{"?q=Dark+mode&tag=checkout&tag=pricing&archived=true", domain.FlagFilter{Search: "Dark mode", Tags: []string{"checkout", "pricing"}, Archived: true}},
		{"?archived=false&tag=beta", domain.FlagFilter{Tags: []string{"beta"}}},
		{"?q=", domain.FlagFilter{}},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			flags := &stubFlags{}
			status, _, res := serveFlags[page](t, flags, http.MethodGet, "/projects/checkout/environments/4/flags"+tt.query+"&limit=20", "")
			if status != http.StatusOK {
				t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
			}
			if want := (domain.ListFlagsQuery{EnvironmentId: 4, Filter: tt.want, Page: domain.PageRequest{Limit: 20}}); !reflect.DeepEqual(flags.list, want) {
				t.Fatalf("query = %+v, want %+v", flags.list, want)
			}
		})
	}
}

func TestListFlagTags(t *testing.T) {
	flags := &stubFlags{tags: []string{"checkout", "pricing"}}
	status, raw, res := serveFlags[[]string](t, flags, http.MethodGet, "/projects/checkout/environments/4/flag-tags", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if flags.listTags != (domain.ListFlagTagsQuery{EnvironmentId: 4}) || !reflect.DeepEqual(res.Data, []string{"checkout", "pricing"}) {
		t.Fatalf("query = %+v, data = %v, want environment 4's tags", flags.listTags, res.Data)
	}
	if !strings.Contains(raw, `"data":["checkout","pricing"]`) {
		t.Fatalf("body = %s, want the tags as a list", raw)
	}

	_, raw, _ = serveFlags[[]string](t, &stubFlags{tags: []string{}}, http.MethodGet, "/projects/checkout/environments/4/flag-tags", "")
	if !strings.Contains(raw, `"data":[]`) {
		t.Fatalf("body = %s, want an empty list", raw)
	}
}

func TestGetFlag(t *testing.T) {
	flags := &stubFlags{}
	status, _, res := serveFlags[map[string]any](t, flags, http.MethodGet, "/projects/checkout/environments/4/flags/9", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	rules, _ := res.Data["rules"].([]any)
	if flags.get != (domain.GetFlagQuery{EnvironmentId: 4, FlagId: 9}) || res.Data["id"] != float64(9) || len(rules) != 1 || rules[0].(map[string]any)["value"] != true {
		t.Fatalf("query = %+v, data = %v", flags.get, res.Data)
	}
}

func TestTestFlag(t *testing.T) {
	flags := &stubFlags{result: domain.FlagTest{
		Reason: domain.FlagTestMatched,
		RuleId: "r2",
		Value:  new(`{"theme":"dark"}`),
		Rules:  []domain.RuleResult{{Id: "r1", Err: domain.ErrInvalidData}, {Id: "r2", Matched: true}},
	}}
	status, _, res := serveFlags[map[string]any](t, flags, http.MethodPost, "/projects/checkout/environments/4/flags/9/test", `{"data": {"Rider": {"age": 40}}}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	rider, _ := flags.test.Data["Rider"].(map[string]any)
	if flags.test.ProjectId != 5 || flags.test.EnvironmentId != 4 || flags.test.FlagId != 9 || rider["age"] != float64(40) {
		t.Fatalf("query = %+v, want project 5, environment 4, flag 9 and the data", flags.test)
	}
	value, _ := res.Data["value"].(map[string]any)
	rules, _ := res.Data["rules"].([]any)
	if res.Data["reason"] != "MATCHED" || res.Data["rule_id"] != "r2" || value["theme"] != "dark" || len(rules) != 2 {
		t.Fatalf("data = %v, want the matched rule, its value as JSON and both results", res.Data)
	}
	first, _ := rules[0].(map[string]any)
	last, _ := rules[1].(map[string]any)
	if first["id"] != "r1" || first["matched"] != false || first["error"] != domain.ErrInvalidData.Error() {
		t.Fatalf("rules[0] = %v, want r1 unmatched with its error", first)
	}
	if message, ok := last["error"]; !ok || message != nil || last["matched"] != true {
		t.Fatalf("rules[1] = %v, want r2 matched with a null error", last)
	}

	_, raw, _ := serveFlags[map[string]any](t, &stubFlags{result: domain.FlagTest{Reason: domain.FlagTestDisabled}}, http.MethodPost, "/projects/checkout/environments/4/flags/9/test", `{"data": {}}`)
	if !strings.Contains(raw, `"data":{"reason":"DISABLED","rule_id":null,"value":null,"rules":[],"rollout":null}`) {
		t.Fatalf("body = %s, want null rule_id and value and no results", raw)
	}
}

func TestUpdateFlag(t *testing.T) {
	flags := &stubFlags{}
	body := `{"version": 3, "name": "Night mode", "description": "Darker", "starts_at": "2026-11-01T00:00:00Z",
		"rules": [{"id": "r1", "expression": "Rider.age > 20", "value": false}, {"value": true}]}`
	status, _, res := serveFlags[map[string]any](t, flags, http.MethodPut, "/projects/checkout/environments/4/flags/9", body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	got := flags.update
	if got.UserId != 1 || got.EnvironmentId != 4 || got.FlagId != 9 || got.Version != 3 || got.Name != "Night mode" || *got.Description != "Darker" {
		t.Fatalf("command = %+v", got)
	}
	if !got.StartsAt.Equal(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)) || got.EndsAt != nil {
		t.Fatalf("command = %+v", got)
	}
	if len(got.Rules) != 2 || got.Rules[0].Id != "r1" || *got.Rules[0].Expression != "Rider.age > 20" || got.Rules[0].Value != "false" || got.Rules[1] != (domain.FlagRule{Value: "true"}) {
		t.Fatalf("rules = %+v, want the kept rule with its id and a new catch-all", got.Rules)
	}
	if rules, _ := res.Data["rules"].([]any); len(rules) != 2 || rules[0].(map[string]any)["id"] != "r1" || rules[1].(map[string]any)["value"] != true {
		t.Fatalf("data = %v", res.Data)
	}

	cleared := `{"version": 3, "name": "Night mode", "rules": [], "starts_at": "2026-11-01T00:00:00Z"}`
	if status, _, res := serveFlags[map[string]any](t, flags, http.MethodPut, "/projects/checkout/environments/4/flags/9", cleared); status != http.StatusOK || flags.update.Rules == nil || len(flags.update.Rules) != 0 {
		t.Fatalf("PUT with no rules = %d, %+v, rules %v, want 200 with an empty list", status, res.Error, flags.update.Rules)
	}
}

func TestListFlagVersions(t *testing.T) {
	next := uint64(2)
	at := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	flags := &stubFlags{next: &next, versions: []domain.FlagVersionWithAuthor{{
		Version: 3,
		Snapshot: domain.FlagSnapshot{
			Schema:      domain.FlagSnapshotSchema,
			Name:        "Night mode",
			Description: new("Darker"),
			Rules:       []domain.FlagRule{{Id: "r1", Expression: new("Rider.age > 20"), Value: "4.5"}},
			StartsAt:    at,
			EndsAt:      new(at.Add(time.Hour)),
		},
		CreatedBy: "Asha",
		CreatedAt: at,
	}}}
	status, _, res := serveFlags[page](t, flags, http.MethodGet, "/projects/checkout/environments/4/flags/9/versions", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if flags.history != (domain.ListFlagVersionsQuery{EnvironmentId: 4, FlagId: 9, Page: domain.PageRequest{Limit: 50}}) {
		t.Fatalf("query = %+v, want flag 9 in environment 4", flags.history)
	}
	if len(res.Data.Items) != 1 || res.Data.NextCursor == nil || *res.Data.NextCursor != 2 {
		t.Fatalf("data = %v, want one version and next_cursor 2", res.Data)
	}
	version := res.Data.Items[0]
	if version["version"] != float64(3) || version["name"] != "Night mode" || version["description"] != "Darker" || version["created_by"] != "Asha" {
		t.Fatalf("version = %v, want version 3 by Asha", version)
	}
	if version["starts_at"] != "2026-11-02T00:00:00Z" || version["ends_at"] != "2026-11-02T01:00:00Z" || version["created_at"] != "2026-11-02T00:00:00Z" {
		t.Fatalf("version = %v, want its schedule and time", version)
	}
	if rules, _ := version["rules"].([]any); len(rules) != 1 || rules[0].(map[string]any)["value"] != 4.5 || rules[0].(map[string]any)["id"] != "r1" {
		t.Fatalf("version = %v, want its rule", version)
	}

	_, body, _ := serveFlags[page](t, &stubFlags{}, http.MethodGet, "/projects/checkout/environments/4/flags/9/versions", "")
	if !strings.Contains(body, `"data":{"items":[],"next_cursor":null}`) {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestRestoreFlagVersion(t *testing.T) {
	flags := &stubFlags{}
	status, _, res := serveFlags[map[string]any](t, flags, http.MethodPost, "/projects/checkout/environments/4/flags/9/versions/2/restore", `{"version": 5}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if flags.restore != (domain.RestoreFlagVersionCommand{UserId: 1, ProjectId: 5, EnvironmentId: 4, FlagId: 9, Version: 5, RestoreVersion: 2}) {
		t.Fatalf("command = %+v, want version 2 restored over version 5", flags.restore)
	}
	if res.Data["id"] != float64(9) || res.Data["version"] != float64(6) {
		t.Fatalf("data = %v, want the flag at its new version", res.Data)
	}
}

func TestPatchFlag(t *testing.T) {
	tests := []struct {
		name string
		body string
		want domain.FlagPatch
	}{
		{"enabled", `{"enabled": true}`, domain.FlagPatch{Enabled: new(true)}},
		{"tags", `{"tags": ["pricing", "checkout"]}`, domain.FlagPatch{Tags: []string{"pricing", "checkout"}}},
		{"no tags", `{"tags": []}`, domain.FlagPatch{Tags: []string{}}},
		{"temporary", `{"temporary": false}`, domain.FlagPatch{Temporary: new(false)}},
		{"every field", `{"enabled": false, "tags": ["beta"], "temporary": true}`, domain.FlagPatch{Enabled: new(false), Tags: []string{"beta"}, Temporary: new(true)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flags := &stubFlags{}
			status, _, res := serveFlags[map[string]any](t, flags, http.MethodPatch, "/projects/checkout/environments/4/flags/9", tt.body)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
			}
			if want := (domain.PatchFlagCommand{UserId: 1, ProjectId: 5, EnvironmentId: 4, ProjectKey: "checkout", EnvironmentKey: "production", FlagId: 9, Patch: tt.want}); !reflect.DeepEqual(flags.patch, want) {
				t.Fatalf("command = %+v, want %+v", flags.patch, want)
			}
			if res.Data["id"] != float64(9) {
				t.Fatalf("data = %v, want the flag", res.Data)
			}
		})
	}
}

func TestArchiveFlags(t *testing.T) {
	flags := &stubFlags{}
	archived, _ := flags.flag(3, 4, "checkout", []domain.FlagRule{})
	archived.ArchivedAt = new(time.Date(2026, 11, 15, 9, 0, 0, 0, time.UTC))
	flags.flags = []domain.Flag{archived}
	status, _, res := serveFlags[[]FlagResponse](t, flags, http.MethodPost, "/projects/checkout/environments/4/flags/archive", `{"flag_ids": [9, 3]}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if want := (domain.ArchiveFlagsCommand{UserId: 1, ProjectId: 5, EnvironmentId: 4, FlagIds: []uint64{9, 3}}); !reflect.DeepEqual(flags.archive, want) {
		t.Fatalf("command = %+v, want %+v", flags.archive, want)
	}
	if len(res.Data) != 1 || res.Data[0].Id != 3 || res.Data[0].ArchivedAt == nil || !res.Data[0].ArchivedAt.Equal(*archived.ArchivedAt) {
		t.Fatalf("data = %+v, want the flag it archived", res.Data)
	}

	_, raw, _ := serveFlags[[]FlagResponse](t, &stubFlags{flags: []domain.Flag{}}, http.MethodPost, "/projects/checkout/environments/4/flags/archive", `{"flag_ids": [3]}`)
	if !strings.Contains(raw, `"data":[]`) {
		t.Fatalf("body = %s, want an empty list when nothing was archived", raw)
	}
}

func TestUnarchiveFlags(t *testing.T) {
	flags := &stubFlags{}
	unarchived, _ := flags.flag(9, 4, "checkout", []domain.FlagRule{})
	flags.flags = []domain.Flag{unarchived}
	status, _, res := serveFlags[[]FlagResponse](t, flags, http.MethodPost, "/projects/checkout/environments/4/flags/unarchive", `{"flag_ids": [9]}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if want := (domain.UnarchiveFlagsCommand{UserId: 1, ProjectId: 5, EnvironmentId: 4, FlagIds: []uint64{9}}); !reflect.DeepEqual(flags.unarchive, want) {
		t.Fatalf("command = %+v, want %+v", flags.unarchive, want)
	}
	if len(res.Data) != 1 || res.Data[0].Id != 9 || res.Data[0].ArchivedAt != nil {
		t.Fatalf("data = %+v, want the flag it unarchived", res.Data)
	}
}

func TestDeleteFlag(t *testing.T) {
	flags := &stubFlags{}
	status, _, res := serveFlags[map[string]any](t, flags, http.MethodDelete, "/projects/checkout/environments/4/flags/9", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if flags.delete != (domain.DeleteFlagCommand{UserId: 1, ProjectId: 5, EnvironmentId: 4, FlagId: 9}) {
		t.Fatalf("command = %+v", flags.delete)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestCompareFlags(t *testing.T) {
	flags := &stubFlags{next: new(uint64(2))}
	source, _ := flags.flag(1, 6, "checkout", []domain.FlagRule{{Id: "r1", Value: "true"}})
	target, _ := flags.flag(3, 4, "checkout", []domain.FlagRule{{Id: "p1", Value: "false"}})
	tips, _ := flags.flag(2, 6, "tips", []domain.FlagRule{})
	flags.comparisons = []domain.FlagComparison{{Source: source, Target: &target}, {Source: tips}}

	status, _, res := serveFlags[PageResponse[FlagComparisonResponse]](t, flags, http.MethodGet, "/projects/checkout/environments/4/flags/compare?source_environment_id=6&differs=true&cursor=1&limit=20", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.CompareFlagsQuery{Access: checkoutAccess, EnvironmentId: 4, SourceEnvironmentId: 6, Differs: true, Page: domain.PageRequest{Cursor: 1, Limit: 20}}
	if !reflect.DeepEqual(flags.compare, want) {
		t.Fatalf("query = %+v, want %+v", flags.compare, want)
	}
	items := res.Data.Items
	if len(items) != 2 || items[0].Source.Id != 1 || items[0].Target == nil || items[0].Target.Id != 3 || items[0].Target.Rules[0].Id != "p1" ||
		items[1].Source.Key != "tips" || items[1].Target != nil || res.Data.NextCursor == nil || *res.Data.NextCursor != 2 {
		t.Fatalf("data = %+v, want both pairs, tips without a target, and the next cursor", res.Data)
	}
}

func TestCompareFlags_AllFlags(t *testing.T) {
	flags := &stubFlags{}
	status, _, res := serveFlags[PageResponse[FlagComparisonResponse]](t, flags, http.MethodGet, "/projects/checkout/environments/4/flags/compare?source_environment_id=6", "")
	if status != http.StatusOK || flags.compare.Differs || flags.compare.Page.Limit != domain.DefaultPageLimit {
		t.Fatalf("status = %d, query = %+v, want every pair from the first page", status, flags.compare)
	}
	if res.Data.Items == nil || len(res.Data.Items) != 0 {
		t.Fatalf("items = %v, want an empty list", res.Data.Items)
	}
}

func TestPromoteFlags(t *testing.T) {
	flags := &stubFlags{}
	checkout, _ := flags.flag(3, 4, "checkout", []domain.FlagRule{{Id: "r1", Value: "true"}})
	tips, _ := flags.flag(10, 4, "tips", []domain.FlagRule{})
	flags.flags = []domain.Flag{checkout, tips}
	body := `{"source_environment_id": 6, "flags": [{"key": "checkout", "version": 4, "target_version": 2}, {"key": "tips", "version": 1, "target_version": null}]}`

	status, _, res := serveFlags[[]FlagResponse](t, flags, http.MethodPost, "/projects/checkout/environments/4/flags/promote", body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.PromoteFlagsCommand{UserId: 1, Access: checkoutAccess, EnvironmentId: 4, SourceEnvironmentId: 6,
		Flags: []domain.FlagPromotion{{Key: "checkout", Version: 4, TargetVersion: new(uint64(2))}, {Key: "tips", Version: 1}}}
	if !reflect.DeepEqual(flags.promote, want) {
		t.Fatalf("command = %+v, want %+v", flags.promote, want)
	}
	if len(res.Data) != 2 || res.Data[0].Id != 3 || res.Data[1].Key != "tips" {
		t.Fatalf("data = %+v, want the promoted flags in order", res.Data)
	}
}

func TestFlags_Error(t *testing.T) {
	update := `{"version": 1, "name": "Dark", "rules": [{"value": true}], "starts_at": "2026-11-01T00:00:00Z"}`
	create := `{"key": "dark", "name": "Dark", "type": "BOOLEAN", "rules": [{"value": true}]}`
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		err        error
		status     int
		message    string
		wantCalled bool
	}{
		{"create missing key", http.MethodPost, "/projects/checkout/environments/4/flags", `{"name": "Dark", "type": "BOOLEAN"}`, nil, http.StatusBadRequest, "key, name and type are required", false},
		{"create invalid body", http.MethodPost, "/projects/checkout/environments/4/flags", `{"key": 1}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"create rules not a list", http.MethodPost, "/projects/checkout/environments/4/flags", `{"key": "dark", "name": "Dark", "type": "BOOLEAN", "rules": {"value": true}}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"create key taken", http.MethodPost, "/projects/checkout/environments/4/flags", create, domain.ErrFlagKeyTaken, http.StatusConflict, domain.ErrFlagKeyTaken.Error(), true},
		{"create invalid rule", http.MethodPost, "/projects/checkout/environments/4/flags", create, domain.ErrInvalidRule, http.StatusBadRequest, domain.ErrInvalidRule.Error(), true},
		{"create unknown rollout key", http.MethodPost, "/projects/checkout/environments/4/flags", `{"key": "dark", "name": "Dark", "type": "BOOLEAN", "rollout": {"type": "PERCENTAGE", "config": {"schema": "v1", "attribute": "Rider.id", "percentage": 5, "seed": "x"}}}`, nil, http.StatusBadRequest, `invalid rollout: json: unknown field "seed"`, false},
		{"create rollout not an object", http.MethodPost, "/projects/checkout/environments/4/flags", `{"key": "dark", "name": "Dark", "type": "BOOLEAN", "rollout": 25}`, nil, http.StatusBadRequest, "invalid rollout: json: cannot unmarshal number into Go value of type handlers.FlagRolloutBody", false},
		{"get non-numeric id", http.MethodGet, "/projects/checkout/environments/4/flags/dark", "", nil, http.StatusBadRequest, "invalid flagId", false},
		{"get id above BIGINT", http.MethodGet, "/projects/checkout/environments/4/flags/9223372036854775808", "", nil, http.StatusBadRequest, "invalid flagId", false},
		{"get missing", http.MethodGet, "/projects/checkout/environments/4/flags/9", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"test missing data", http.MethodPost, "/projects/checkout/environments/4/flags/9/test", `{}`, nil, http.StatusBadRequest, "data is required", false},
		{"test null data", http.MethodPost, "/projects/checkout/environments/4/flags/9/test", `{"data": null}`, nil, http.StatusBadRequest, "data is required", false},
		{"test data not an object", http.MethodPost, "/projects/checkout/environments/4/flags/9/test", `{"data": [1]}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"test non-numeric id", http.MethodPost, "/projects/checkout/environments/4/flags/dark/test", `{"data": {}}`, nil, http.StatusBadRequest, "invalid flagId", false},
		{"test missing", http.MethodPost, "/projects/checkout/environments/4/flags/9/test", `{"data": {}}`, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"update missing version", http.MethodPut, "/projects/checkout/environments/4/flags/9", `{"name": "Dark", "rules": [], "starts_at": "2026-11-01T00:00:00Z"}`, nil, http.StatusBadRequest, "version, name, rules and starts_at are required", false},
		{"update missing rules", http.MethodPut, "/projects/checkout/environments/4/flags/9", `{"version": 1, "name": "Dark", "starts_at": "2026-11-01T00:00:00Z"}`, nil, http.StatusBadRequest, "version, name, rules and starts_at are required", false},
		{"update null rules", http.MethodPut, "/projects/checkout/environments/4/flags/9", `{"version": 1, "name": "Dark", "rules": null, "starts_at": "2026-11-01T00:00:00Z"}`, nil, http.StatusBadRequest, "version, name, rules and starts_at are required", false},
		{"update missing starts_at", http.MethodPut, "/projects/checkout/environments/4/flags/9", `{"version": 1, "name": "Dark", "rules": []}`, nil, http.StatusBadRequest, "version, name, rules and starts_at are required", false},
		{"update changed", http.MethodPut, "/projects/checkout/environments/4/flags/9", update, domain.ErrFlagChanged, http.StatusConflict, domain.ErrFlagChanged.Error(), true},
		{"update missing", http.MethodPut, "/projects/checkout/environments/4/flags/9", update, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"versions non-numeric id", http.MethodGet, "/projects/checkout/environments/4/flags/dark/versions", "", nil, http.StatusBadRequest, "invalid flagId", false},
		{"versions missing flag", http.MethodGet, "/projects/checkout/environments/4/flags/9/versions", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"restore missing version", http.MethodPost, "/projects/checkout/environments/4/flags/9/versions/2/restore", `{}`, nil, http.StatusBadRequest, "version is required", false},
		{"restore invalid body", http.MethodPost, "/projects/checkout/environments/4/flags/9/versions/2/restore", `{"version": "5"}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"restore non-numeric version", http.MethodPost, "/projects/checkout/environments/4/flags/9/versions/first/restore", `{"version": 5}`, nil, http.StatusBadRequest, "invalid version", false},
		{"restore version zero", http.MethodPost, "/projects/checkout/environments/4/flags/9/versions/0/restore", `{"version": 5}`, nil, http.StatusBadRequest, "invalid version", false},
		{"restore changed", http.MethodPost, "/projects/checkout/environments/4/flags/9/versions/2/restore", `{"version": 5}`, domain.ErrFlagChanged, http.StatusConflict, domain.ErrFlagChanged.Error(), true},
		{"restore unknown version", http.MethodPost, "/projects/checkout/environments/4/flags/9/versions/2/restore", `{"version": 5}`, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"restore invalid rule", http.MethodPost, "/projects/checkout/environments/4/flags/9/versions/2/restore", `{"version": 5}`, domain.ErrInvalidRule, http.StatusBadRequest, domain.ErrInvalidRule.Error(), true},
		{"list invalid archived", http.MethodGet, "/projects/checkout/environments/4/flags?archived=yes", "", nil, http.StatusBadRequest, "archived must be true or false", false},
		{"list invalid cursor", http.MethodGet, "/projects/checkout/environments/4/flags?cursor=-1&q=dark", "", nil, http.StatusBadRequest, "invalid cursor or limit", false},
		{"tags failed", http.MethodGet, "/projects/checkout/environments/4/flag-tags", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"patch no fields", http.MethodPatch, "/projects/checkout/environments/4/flags/9", `{}`, nil, http.StatusBadRequest, "enabled, tags or temporary is required", false},
		{"patch null tags", http.MethodPatch, "/projects/checkout/environments/4/flags/9", `{"tags": null}`, nil, http.StatusBadRequest, "enabled, tags or temporary is required", false},
		{"patch invalid body", http.MethodPatch, "/projects/checkout/environments/4/flags/9", `{"enabled": "yes"}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"patch tags not a list", http.MethodPatch, "/projects/checkout/environments/4/flags/9", `{"tags": "beta"}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"patch invalid tag", http.MethodPatch, "/projects/checkout/environments/4/flags/9", `{"tags": ["Beta"]}`, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"patch archived", http.MethodPatch, "/projects/checkout/environments/4/flags/9", `{"enabled": true}`, domain.ErrFlagArchived, http.StatusConflict, "flag is archived", true},
		{"patch pending", http.MethodPatch, "/projects/checkout/environments/4/flags/9", `{"enabled": false}`, fmt.Errorf("dark: %w (#12)", domain.ErrChangeRequestPending), http.StatusConflict, "dark: a change request is already pending (#12)", true},
		{"patch missing", http.MethodPatch, "/projects/checkout/environments/4/flags/9", `{"enabled": true}`, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"update archived", http.MethodPut, "/projects/checkout/environments/4/flags/9", update, domain.ErrFlagArchived, http.StatusConflict, "flag is archived", true},
		{"restore archived", http.MethodPost, "/projects/checkout/environments/4/flags/9/versions/2/restore", `{"version": 5}`, domain.ErrFlagArchived, http.StatusConflict, "flag is archived", true},
		{"archive missing flag_ids", http.MethodPost, "/projects/checkout/environments/4/flags/archive", `{}`, nil, http.StatusBadRequest, "flag_ids is required", false},
		{"archive no flag_ids", http.MethodPost, "/projects/checkout/environments/4/flags/archive", `{"flag_ids": []}`, nil, http.StatusBadRequest, "flag_ids is required", false},
		{"archive invalid body", http.MethodPost, "/projects/checkout/environments/4/flags/archive", `{"flag_ids": ["9"]}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"archive id over BIGINT", http.MethodPost, "/projects/checkout/environments/4/flags/archive", `{"flag_ids": [9223372036854775808]}`, nil, http.StatusBadRequest, "invalid flag_ids", false},
		{"archive a flag that's on", http.MethodPost, "/projects/checkout/environments/4/flags/archive", `{"flag_ids": [9]}`, domain.ErrFlagEnabled, http.StatusConflict, domain.ErrFlagEnabled.Error(), true},
		{"archive unknown id", http.MethodPost, "/projects/checkout/environments/4/flags/archive", `{"flag_ids": [9]}`, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"unarchive missing flag_ids", http.MethodPost, "/projects/checkout/environments/4/flags/unarchive", `{}`, nil, http.StatusBadRequest, "flag_ids is required", false},
		{"unarchive id over BIGINT", http.MethodPost, "/projects/checkout/environments/4/flags/unarchive", `{"flag_ids": [9, 9223372036854775808]}`, nil, http.StatusBadRequest, "invalid flag_ids", false},
		{"unarchive unknown id", http.MethodPost, "/projects/checkout/environments/4/flags/unarchive", `{"flag_ids": [9]}`, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"delete missing", http.MethodDelete, "/projects/checkout/environments/4/flags/9", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"compare missing source", http.MethodGet, "/projects/checkout/environments/4/flags/compare", "", nil, http.StatusBadRequest, "source_environment_id is required", false},
		{"compare non-numeric source", http.MethodGet, "/projects/checkout/environments/4/flags/compare?source_environment_id=staging", "", nil, http.StatusBadRequest, "invalid source_environment_id", false},
		{"compare source zero", http.MethodGet, "/projects/checkout/environments/4/flags/compare?source_environment_id=0", "", nil, http.StatusBadRequest, "invalid source_environment_id", false},
		{"compare invalid differs", http.MethodGet, "/projects/checkout/environments/4/flags/compare?source_environment_id=6&differs=yes", "", nil, http.StatusBadRequest, "differs must be true or false", false},
		{"compare invalid cursor", http.MethodGet, "/projects/checkout/environments/4/flags/compare?source_environment_id=6&cursor=-1", "", nil, http.StatusBadRequest, "invalid cursor or limit", false},
		{"compare unknown source", http.MethodGet, "/projects/checkout/environments/4/flags/compare?source_environment_id=99", "", domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"compare source not readable", http.MethodGet, "/projects/checkout/environments/4/flags/compare?source_environment_id=6", "", domain.ErrForbidden, http.StatusForbidden, domain.ErrForbidden.Error(), true},
		{"promote missing source", http.MethodPost, "/projects/checkout/environments/4/flags/promote", `{"flags": [{"key": "checkout", "version": 1}]}`, nil, http.StatusBadRequest, "source_environment_id and flags are required", false},
		{"promote source over BIGINT", http.MethodPost, "/projects/checkout/environments/4/flags/promote", `{"source_environment_id": 9223372036854775808, "flags": [{"key": "checkout", "version": 1}]}`, nil, http.StatusBadRequest, "invalid source_environment_id", false},
		{"promote no flags", http.MethodPost, "/projects/checkout/environments/4/flags/promote", `{"source_environment_id": 6, "flags": []}`, nil, http.StatusBadRequest, "source_environment_id and flags are required", false},
		{"promote missing version", http.MethodPost, "/projects/checkout/environments/4/flags/promote", `{"source_environment_id": 6, "flags": [{"key": "checkout"}]}`, nil, http.StatusBadRequest, "each flag needs key and version", false},
		{"promote missing key", http.MethodPost, "/projects/checkout/environments/4/flags/promote", `{"source_environment_id": 6, "flags": [{"version": 1}]}`, nil, http.StatusBadRequest, "each flag needs key and version", false},
		{"promote invalid body", http.MethodPost, "/projects/checkout/environments/4/flags/promote", `{"source_environment_id": "6", "flags": []}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"promote changed", http.MethodPost, "/projects/checkout/environments/4/flags/promote", `{"source_environment_id": 6, "flags": [{"key": "checkout", "version": 1}]}`, domain.ErrFlagChanged, http.StatusConflict, domain.ErrFlagChanged.Error(), true},
		{"promote key taken", http.MethodPost, "/projects/checkout/environments/4/flags/promote", `{"source_environment_id": 6, "flags": [{"key": "checkout", "version": 1}]}`, domain.ErrFlagKeyTaken, http.StatusConflict, domain.ErrFlagKeyTaken.Error(), true},
		{"promote type differs", http.MethodPost, "/projects/checkout/environments/4/flags/promote", `{"source_environment_id": 6, "flags": [{"key": "checkout", "version": 1}]}`, domain.ErrFlagTypeDiffers, http.StatusConflict, domain.ErrFlagTypeDiffers.Error(), true},
		{"promote archived", http.MethodPost, "/projects/checkout/environments/4/flags/promote", `{"source_environment_id": 6, "flags": [{"key": "checkout", "version": 1}]}`, domain.ErrFlagArchived, http.StatusConflict, domain.ErrFlagArchived.Error(), true},
		{"promote without flag:create", http.MethodPost, "/projects/checkout/environments/4/flags/promote", `{"source_environment_id": 6, "flags": [{"key": "checkout", "version": 1}]}`, domain.ErrForbidden, http.StatusForbidden, domain.ErrForbidden.Error(), true},
		{"promote unknown flag", http.MethodPost, "/projects/checkout/environments/4/flags/promote", `{"source_environment_id": 6, "flags": [{"key": "ghost", "version": 1}]}`, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flags := &stubFlags{err: tt.err}
			status, _, res := serveFlags[any](t, flags, tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if flags.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", flags.called, tt.wantCalled)
			}
			if res.Error == nil || res.Error.Message != tt.message {
				t.Fatalf("error = %+v, want message %q", res.Error, tt.message)
			}
			if res.Data != nil {
				t.Fatalf("data = %v, want null", res.Data)
			}
		})
	}
}

func TestCreateFlag_Rollout(t *testing.T) {
	flags := &stubFlags{}
	body := `{"key": "dark", "name": "Dark mode", "type": "BOOLEAN", "rollout": {"type": "GRADUAL", "starts_at": "2026-11-05T09:00:00Z",
		"config": {"schema": "v1", "attribute": "Rider.id", "steps": [{"after_minutes": 0, "percentage": 10}, {"after_minutes": 2880, "percentage": 25.5}]}}}`
	status, _, res := serveFlags[map[string]any](t, flags, http.MethodPost, "/projects/checkout/environments/4/flags", body)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	starts := time.Date(2026, 11, 5, 9, 0, 0, 0, time.UTC)
	want := &domain.FlagRollout{Type: domain.GRADUAL, StartsAt: &starts, Config: domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id",
		Steps: []domain.RolloutStep{{AfterMinutes: 0, Percentage: 10}, {AfterMinutes: 2880, Percentage: 25.5}}}}
	if flags.create.ProjectId != 5 || !reflect.DeepEqual(flags.create.Rollout, want) {
		t.Fatalf("command = %+v with rollout %+v, want project 5 and %+v", flags.create, flags.create.Rollout, want)
	}
	wantBody := map[string]any{"type": "GRADUAL", "starts_at": "2026-11-05T09:00:00Z", "config": map[string]any{"schema": "v1", "attribute": "Rider.id",
		"steps": []any{map[string]any{"after_minutes": float64(0), "percentage": float64(10)}, map[string]any{"after_minutes": float64(2880), "percentage": 25.5}}}}
	if !reflect.DeepEqual(res.Data["rollout"], wantBody) {
		t.Fatalf("rollout = %v, want %v", res.Data["rollout"], wantBody)
	}

	_, raw, _ := serveFlags[map[string]any](t, &stubFlags{}, http.MethodPost, "/projects/checkout/environments/4/flags",
		`{"key": "dark", "name": "Dark mode", "type": "BOOLEAN", "rollout": {"type": "PERCENTAGE", "config": {"schema": "v1", "attribute": "Rider.id", "percentage": 0}}}`)
	if !strings.Contains(raw, `"rollout":{"type":"PERCENTAGE","config":{"schema":"v1","attribute":"Rider.id","percentage":0}}`) {
		t.Fatalf("body = %s, want a 0%% rollout without steps or a start", raw)
	}
	_, raw, _ = serveFlags[map[string]any](t, &stubFlags{}, http.MethodPost, "/projects/checkout/environments/4/flags", `{"key": "dark", "name": "Dark mode", "type": "BOOLEAN", "rollout": null}`)
	if !strings.Contains(raw, `"rollout":null`) {
		t.Fatalf("body = %s, want no rollout", raw)
	}
}

func TestUpdateFlag_Rollout(t *testing.T) {
	flags := &stubFlags{}
	body := `{"version": 3, "name": "Night mode", "rules": [], "starts_at": "2026-11-01T00:00:00Z",
		"rollout": {"type": "PERCENTAGE", "config": {"schema": "v1", "attribute": "Rider.id", "percentage": 25}}}`
	status, _, res := serveFlags[map[string]any](t, flags, http.MethodPut, "/projects/checkout/environments/4/flags/9", body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := &domain.FlagRollout{Type: domain.PERCENTAGE, Config: domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id", Percentage: new(25.0)}}
	if flags.update.ProjectId != 5 || !reflect.DeepEqual(flags.update.Rollout, want) {
		t.Fatalf("command = %+v with rollout %+v, want project 5 and %+v", flags.update, flags.update.Rollout, want)
	}

	cleared := &stubFlags{}
	serveFlags[map[string]any](t, cleared, http.MethodPut, "/projects/checkout/environments/4/flags/9", `{"version": 3, "name": "Night mode", "rules": [], "starts_at": "2026-11-01T00:00:00Z"}`)
	if cleared.update.Rollout != nil {
		t.Fatalf("rollout = %+v, want none when it's left out", cleared.update.Rollout)
	}
}

func TestTestFlag_Rollout(t *testing.T) {
	result := domain.FlagTest{Reason: domain.FlagTestNotInRollout, Rules: []domain.RuleResult{}, Rollout: &domain.FlagRolloutTest{Percentage: 25, Evaluation: domain.RolloutEvaluation{Bucket: 80.12}}}
	_, raw, _ := serveFlags[map[string]any](t, &stubFlags{result: result}, http.MethodPost, "/projects/checkout/environments/4/flags/9/test", `{"data": {}}`)
	if !strings.Contains(raw, `"reason":"NOT_IN_ROLLOUT"`) || !strings.Contains(raw, `"rollout":{"percentage":25,"bucket":80.12,"included":false,"error":null}`) {
		t.Fatalf("body = %s, want the rollout outside its percentage", raw)
	}

	missing := domain.FlagTest{Reason: domain.FlagTestNotInRollout, Rules: []domain.RuleResult{}, Rollout: &domain.FlagRolloutTest{Percentage: 25, Evaluation: domain.RolloutEvaluation{Bucket: 12, Err: domain.ErrInvalidData}}}
	_, raw, _ = serveFlags[map[string]any](t, &stubFlags{result: missing}, http.MethodPost, "/projects/checkout/environments/4/flags/9/test", `{"data": {}}`)
	if !strings.Contains(raw, `"rollout":{"percentage":25,"bucket":null,"included":false,"error":"data does not fit rule"}`) {
		t.Fatalf("body = %s, want a null bucket and the error", raw)
	}
}
