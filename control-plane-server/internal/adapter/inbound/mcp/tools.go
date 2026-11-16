package mcp

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type pageInput struct {
	Cursor uint64 `json:"cursor,omitzero" jsonschema:"next_cursor from the previous page; leave out for the first page"`
	Limit  int    `json:"limit,omitzero" jsonschema:"Items per page, 1 to 100; 50 when left out"`
}

type projectInput struct {
	ProjectKey string `json:"project_key" jsonschema:"The project's key, from list_projects"`
}

type environmentInput struct {
	projectInput
	EnvironmentId uint64 `json:"environment_id" jsonschema:"The environment's id, from list_environments"`
}

type listChangeRequestsInput struct {
	projectInput
	pageInput
	Status        string `json:"status,omitzero" jsonschema:"PENDING, APPLIED or CLOSED; every status when left out"`
	EnvironmentId uint64 `json:"environment_id,omitzero" jsonschema:"Only this environment's requests, from list_environments; segment requests belong to none"`
}

type changeRequestInput struct {
	projectInput
	ChangeRequestId uint64 `json:"change_request_id" jsonschema:"The request's id, from a write tool or list_change_requests"`
}

type flagInput struct {
	environmentInput
	FlagId uint64 `json:"flag_id" jsonschema:"The flag's id, from list_flags"`
}

type listProjectItemsInput struct {
	projectInput
	pageInput
}

type checkRulesInput struct {
	projectInput
	checkRulesBody
}

type checkRulesBody struct {
	Expressions []string `json:"expressions" jsonschema:"1 to 50 rule expressions to check, such as a flag's rules"`
}

type listFlagsInput struct {
	environmentInput
	pageInput
	Query    string   `json:"q,omitzero" jsonschema:"Only flags whose key or name contains this, ignoring case"`
	Tags     []string `json:"tags,omitzero" jsonschema:"Only flags with every one of these tags"`
	Archived bool     `json:"archived,omitzero" jsonschema:"true lists only archived flags; otherwise only active ones"`
}

type listFlagVersionsInput struct {
	flagInput
	pageInput
}

type testFlagInput struct {
	flagInput
	testFlagBody
}

type testFlagBody struct {
	Data map[string]any `json:"data" jsonschema:"Sample data as a service would send it, such as {\"Rider\": {\"city\": \"Bangalore\", \"age\": 40}}"`
}

type compareFlagsInput struct {
	projectInput
	pageInput
	EnvironmentId       uint64 `json:"environment_id" jsonschema:"The id of the target environment, the one promotion would change"`
	SourceEnvironmentId uint64 `json:"source_environment_id" jsonschema:"The id of the environment to copy flags from, in the same project"`
	Differs             bool   `json:"differs,omitzero" jsonschema:"true lists only the flags promotion would change"`
}

type ruleInput struct {
	Id         string `json:"id,omitzero" jsonschema:"The rule's id from get_flag, to keep it; leave out for a new rule"`
	Expression string `json:"expression,omitzero" jsonschema:"A rule expression, such as Rider.age > 20; leave out to match everyone (last rule only)"`
	Value      any    `json:"value" jsonschema:"The value served when the rule matches, of the flag's type: true, \"blue\", 4.5, or an object or array for JSON"`
}

type rolloutInput struct {
	Type     string             `json:"type" jsonschema:"PERCENTAGE or GRADUAL"`
	StartsAt string             `json:"starts_at,omitzero" jsonschema:"When a GRADUAL ramp starts, RFC 3339; required for GRADUAL, refused for PERCENTAGE"`
	Config   rolloutConfigInput `json:"config"`
}

type rolloutConfigInput struct {
	Schema     string             `json:"schema" jsonschema:"Always v1"`
	Attribute  string             `json:"attribute" jsonschema:"An identifier attribute that splits subjects, such as Rider.id, from list_attributes"`
	Percentage *float64           `json:"percentage,omitzero" jsonschema:"PERCENTAGE only: the share of subjects served, 0 to 100"`
	Steps      []rolloutStepInput `json:"steps,omitzero" jsonschema:"GRADUAL only: 1 to 20 steps, each later and higher than the one before"`
}

type rolloutStepInput struct {
	AfterMinutes uint64  `json:"after_minutes" jsonschema:"Minutes after starts_at"`
	Percentage   float64 `json:"percentage" jsonschema:"The share of subjects served from then on, 0 to 100"`
}

type createFlagInput struct {
	environmentInput
	createFlagBody
}

type createFlagBody struct {
	Key         string        `json:"key" jsonschema:"Unique in the environment and never changed: a-z, 0-9, _ and -, at most 64 characters"`
	Name        string        `json:"name" jsonschema:"At most 255 characters"`
	Description string        `json:"description,omitzero"`
	Type        string        `json:"type" jsonschema:"BOOLEAN, STRING, NUMBER or JSON; never changed"`
	Enabled     bool          `json:"enabled,omitzero" jsonschema:"Whether the flag is on; off when left out"`
	Tags        []string      `json:"tags,omitzero" jsonschema:"Up to 20 labels, each like a key"`
	Temporary   *bool         `json:"temporary,omitzero" jsonschema:"false for a permanent flag such as a kill switch; true when left out"`
	Rules       []ruleInput   `json:"rules,omitzero" jsonschema:"Up to 50 rules in evaluation order; the first that matches decides the value"`
	Rollout     *rolloutInput `json:"rollout,omitzero" jsonschema:"Serves the flag to a percentage of subjects; copy one from list_rollout_strategies"`
	StartsAt    string        `json:"starts_at,omitzero" jsonschema:"When the flag starts serving, RFC 3339; now when left out"`
	EndsAt      string        `json:"ends_at,omitzero" jsonschema:"When the flag stops serving, RFC 3339; after starts_at"`
}

type updateFlagInput struct {
	flagInput
	updateFlagBody
}

type updateFlagBody struct {
	Version     uint64        `json:"version" jsonschema:"The flag's current version, from get_flag"`
	Name        string        `json:"name" jsonschema:"At most 255 characters"`
	Description string        `json:"description,omitzero" jsonschema:"Cleared when left out"`
	Rules       []ruleInput   `json:"rules" jsonschema:"Every rule, in evaluation order; [] clears them. Send each kept rule's id"`
	Rollout     *rolloutInput `json:"rollout,omitzero" jsonschema:"Removed when left out"`
	StartsAt    string        `json:"starts_at" jsonschema:"When the flag starts serving, RFC 3339; send the current one to keep it"`
	EndsAt      string        `json:"ends_at,omitzero" jsonschema:"When the flag stops serving, RFC 3339; cleared when left out"`
}

type patchFlagInput struct {
	flagInput
	patchFlagBody
}

type patchFlagBody struct {
	Enabled   *bool    `json:"enabled,omitzero" jsonschema:"true turns the flag on, false off"`
	Tags      []string `json:"tags,omitzero" jsonschema:"Replaces the flag's tags; [] clears them"`
	Temporary *bool    `json:"temporary,omitzero" jsonschema:"false for a permanent flag such as a kill switch"`
}

type restoreFlagVersionInput struct {
	flagInput
	Version        uint64 `json:"version" jsonschema:"The version to bring back, from list_flag_versions"`
	CurrentVersion uint64 `json:"current_version" jsonschema:"The flag's current version, from get_flag"`
}

type flagIdsInput struct {
	environmentInput
	flagIdsBody
}

type flagIdsBody struct {
	FlagIds []uint64 `json:"flag_ids" jsonschema:"1 to 100 ids of flags in the environment"`
}

type promoteFlagsInput struct {
	projectInput
	EnvironmentId uint64 `json:"environment_id" jsonschema:"The id of the target environment, the one the flags are copied into"`
	promoteFlagsBody
}

type promoteFlagsBody struct {
	SourceEnvironmentId uint64             `json:"source_environment_id" jsonschema:"The id of the environment to copy flags from, in the same project"`
	Flags               []promoteFlagInput `json:"flags" jsonschema:"1 to 100 flags, as compare_flags listed them"`
}

type promoteFlagInput struct {
	Key           string  `json:"key" jsonschema:"The flag's key"`
	Version       uint64  `json:"version" jsonschema:"The source flag's version from compare_flags"`
	TargetVersion *uint64 `json:"target_version,omitzero" jsonschema:"The target flag's version from compare_flags; leave out when the target has no flag with the key"`
}

func addTools(server *sdk.Server, api routes) {
	sdk.AddTool(server, &sdk.Tool{Name: "list_projects", Annotations: readOnly(),
		Description: "List the projects you can read, across your organizations. Each has the key other tools take."},
		func(ctx context.Context, req *sdk.CallToolRequest, in pageInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodGet, "/projects", pageQuery(in.Cursor, in.Limit), nil)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "get_project", Annotations: readOnly(),
		Description: "Get a project by its key."},
		func(ctx context.Context, req *sdk.CallToolRequest, in projectInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodGet, projectPath(in.ProjectKey), nil, nil)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "list_environments", Annotations: readOnly(),
		Description: "List a project's environments, such as staging and production. Each has the id flag tools take."},
		func(ctx context.Context, req *sdk.CallToolRequest, in listProjectItemsInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodGet, projectPath(in.ProjectKey)+"/environments", pageQuery(in.Cursor, in.Limit), nil)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "list_attributes", Annotations: readOnly(),
		Description: "List the context attributes a project's services send, such as Rider.city, with their types, allowed values and whether they identify a subject. Rules compare these paths."},
		func(ctx context.Context, req *sdk.CallToolRequest, in listProjectItemsInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodGet, projectPath(in.ProjectKey)+"/attributes", pageQuery(in.Cursor, in.Limit), nil)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "list_segments", Annotations: readOnly(),
		Description: "List a project's segments: named expressions that rules refer to with in segment \"<key>\"."},
		func(ctx context.Context, req *sdk.CallToolRequest, in listProjectItemsInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodGet, projectPath(in.ProjectKey)+"/segments", pageQuery(in.Cursor, in.Limit), nil)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "list_rollout_strategies", Annotations: readOnly(),
		Description: "List a project's rollout strategies: percentage and gradual rollouts a flag can copy into its rollout."},
		func(ctx context.Context, req *sdk.CallToolRequest, in listProjectItemsInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodGet, projectPath(in.ProjectKey)+"/rollout-strategies", pageQuery(in.Cursor, in.Limit), nil)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "check_rules", Annotations: readOnly(),
		Description: "Check rule expressions against the project's attributes and segments before saving them. Each result has a syntax error, or warnings such as UNKNOWN_ATTRIBUTE, WRONG_TYPE, UNEXPECTED_VALUE and UNKNOWN_SEGMENT. Saves nothing."},
		func(ctx context.Context, req *sdk.CallToolRequest, in checkRulesInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodPost, projectPath(in.ProjectKey)+"/attributes/check", nil, in.checkRulesBody)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "list_flags", Annotations: readOnly(),
		Description: "List an environment's flags, filtered by text, tags or archived. Items leave out rules and version; get_flag has them."},
		func(ctx context.Context, req *sdk.CallToolRequest, in listFlagsInput) (*sdk.CallToolResult, any, error) {
			query := pageQuery(in.Cursor, in.Limit)
			if in.Query != "" {
				query.Set("q", in.Query)
			}
			for _, tag := range in.Tags {
				query.Add("tag", tag)
			}
			if in.Archived {
				query.Set("archived", "true")
			}
			return api.call(ctx, req, http.MethodGet, environmentPath(in.ProjectKey, in.EnvironmentId)+"/flags", query, nil)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "list_flag_tags", Annotations: readOnly(),
		Description: "List the tags an environment's flags use, archived flags included."},
		func(ctx context.Context, req *sdk.CallToolRequest, in environmentInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodGet, environmentPath(in.ProjectKey, in.EnvironmentId)+"/flag-tags", nil, nil)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "get_flag", Annotations: readOnly(),
		Description: "Get a flag with its rules, rollout, schedule and current version."},
		func(ctx context.Context, req *sdk.CallToolRequest, in flagInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodGet, flagPath(in.ProjectKey, in.EnvironmentId, in.FlagId), nil, nil)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "list_flag_versions", Annotations: readOnly(),
		Description: "List a flag's saved versions, newest first, with who saved each one."},
		func(ctx context.Context, req *sdk.CallToolRequest, in listFlagVersionsInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodGet, flagPath(in.ProjectKey, in.EnvironmentId, in.FlagId)+"/versions", pageQuery(in.Cursor, in.Limit), nil)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "test_flag", Annotations: readOnly(),
		Description: "Evaluate a saved flag against sample data and say what a service would get: the reason (DISABLED, NOT_STARTED, ENDED, NOT_IN_ROLLOUT, NO_MATCH or MATCHED), the matching rule, the value and each rule's result. Rules are evaluated even while the flag is off. Changes nothing."},
		func(ctx context.Context, req *sdk.CallToolRequest, in testFlagInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodPost, flagPath(in.ProjectKey, in.EnvironmentId, in.FlagId)+"/test", nil, in.testFlagBody)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "compare_flags", Annotations: readOnly(),
		Description: "Compare a source environment's active flags with the target environment's flags of the same key, to preview promote_flags. Each item is {source, target}; target is null when the target has no flag with the key."},
		func(ctx context.Context, req *sdk.CallToolRequest, in compareFlagsInput) (*sdk.CallToolResult, any, error) {
			query := pageQuery(in.Cursor, in.Limit)
			query.Set("source_environment_id", strconv.FormatUint(in.SourceEnvironmentId, 10))
			if in.Differs {
				query.Set("differs", "true")
			}
			return api.call(ctx, req, http.MethodGet, environmentPath(in.ProjectKey, in.EnvironmentId)+"/flags/compare", query, nil)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "list_change_requests", Annotations: readOnly(),
		Description: "List a project's change requests, newest first: changes in protected environments waiting for a person's approval, and earlier ones that were applied or closed."},
		func(ctx context.Context, req *sdk.CallToolRequest, in listChangeRequestsInput) (*sdk.CallToolResult, any, error) {
			query := pageQuery(in.Cursor, in.Limit)
			if in.Status != "" {
				query.Set("status", in.Status)
			}
			if in.EnvironmentId != 0 {
				query.Set("environment_id", strconv.FormatUint(in.EnvironmentId, 10))
			}
			return api.call(ctx, req, http.MethodGet, projectPath(in.ProjectKey)+"/change-requests", query, nil)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "get_change_request", Annotations: readOnly(),
		Description: "Get a change request with what it proposes and its status: PENDING, APPLIED or CLOSED. Only a person can approve or close one, in Beacon."},
		func(ctx context.Context, req *sdk.CallToolRequest, in changeRequestInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodGet, projectPath(in.ProjectKey)+"/change-requests/"+strconv.FormatUint(in.ChangeRequestId, 10), nil, nil)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "create_flag", Annotations: writes(false, false),
		Description: "Create a flag in an environment. It is off unless enabled is true; check its rules with check_rules and test it with test_flag before turning it on."},
		func(ctx context.Context, req *sdk.CallToolRequest, in createFlagInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodPost, environmentPath(in.ProjectKey, in.EnvironmentId)+"/flags", nil, in.createFlagBody)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "update_flag", Annotations: writes(true, false),
		Description: "Replace a flag's name, description, rules, rollout, starts_at and ends_at, saving a new version. Fields left out are cleared, so send the ones to keep from get_flag. Its on/off state, tags and temporary mark are set with patch_flag."},
		func(ctx context.Context, req *sdk.CallToolRequest, in updateFlagInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodPut, flagPath(in.ProjectKey, in.EnvironmentId, in.FlagId), nil, in.updateFlagBody)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "patch_flag", Annotations: writes(false, true),
		Description: "Turn a flag on or off, or set its tags or temporary mark, without saving a new version. Fields left out stay as they are."},
		func(ctx context.Context, req *sdk.CallToolRequest, in patchFlagInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodPatch, flagPath(in.ProjectKey, in.EnvironmentId, in.FlagId), nil, in.patchFlagBody)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "restore_flag_version", Annotations: writes(true, false),
		Description: "Bring back an earlier version's name, description, rules, rollout and schedule as the flag's next version. The on/off state stays as it is."},
		func(ctx context.Context, req *sdk.CallToolRequest, in restoreFlagVersionInput) (*sdk.CallToolResult, any, error) {
			path := flagPath(in.ProjectKey, in.EnvironmentId, in.FlagId) + "/versions/" + strconv.FormatUint(in.Version, 10) + "/restore"
			return api.call(ctx, req, http.MethodPost, path, nil, map[string]uint64{"version": in.CurrentVersion})
		})
	sdk.AddTool(server, &sdk.Tool{Name: "archive_flags", Annotations: writes(false, true),
		Description: "Archive flags that are off, keeping their history. Archived flags are read-only and left out of list_flags unless archived is true."},
		func(ctx context.Context, req *sdk.CallToolRequest, in flagIdsInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodPost, environmentPath(in.ProjectKey, in.EnvironmentId)+"/flags/archive", nil, in.flagIdsBody)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "unarchive_flags", Annotations: writes(false, true),
		Description: "Bring archived flags back. They stay off."},
		func(ctx context.Context, req *sdk.CallToolRequest, in flagIdsInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodPost, environmentPath(in.ProjectKey, in.EnvironmentId)+"/flags/unarchive", nil, in.flagIdsBody)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "promote_flags", Annotations: writes(true, false),
		Description: "Copy flags from a source environment into the target, as compare_flags previewed them: name, description, rules, rollout, schedule, tags and temporary. The target keeps its on/off state, and its starts_at when both have passed; a flag it creates is off. All flags are promoted or none."},
		func(ctx context.Context, req *sdk.CallToolRequest, in promoteFlagsInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodPost, environmentPath(in.ProjectKey, in.EnvironmentId)+"/flags/promote", nil, in.promoteFlagsBody)
		})
	sdk.AddTool(server, &sdk.Tool{Name: "delete_flag", Annotations: writes(true, true),
		Description: "Delete a flag from an environment and free its key. Services stop getting it."},
		func(ctx context.Context, req *sdk.CallToolRequest, in flagInput) (*sdk.CallToolResult, any, error) {
			return api.call(ctx, req, http.MethodDelete, flagPath(in.ProjectKey, in.EnvironmentId, in.FlagId), nil, nil)
		})
}

func readOnly() *sdk.ToolAnnotations {
	return &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}
}

func writes(destructive, idempotent bool) *sdk.ToolAnnotations {
	return &sdk.ToolAnnotations{DestructiveHint: new(destructive), IdempotentHint: idempotent, OpenWorldHint: new(false)}
}

func pageQuery(cursor uint64, limit int) url.Values {
	query := url.Values{}
	if cursor != 0 {
		query.Set("cursor", strconv.FormatUint(cursor, 10))
	}
	if limit != 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	return query
}

func projectPath(projectKey string) string {
	return "/projects/" + url.PathEscape(projectKey)
}

func environmentPath(projectKey string, environmentId uint64) string {
	return projectPath(projectKey) + "/environments/" + strconv.FormatUint(environmentId, 10)
}

func flagPath(projectKey string, environmentId, flagId uint64) string {
	return environmentPath(projectKey, environmentId) + "/flags/" + strconv.FormatUint(flagId, 10)
}
