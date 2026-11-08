package service

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const (
	maxContextAttributes  = 500
	maxAllowedValues      = 250
	maxAllowedValueLength = 255
	maxPathLength         = 255
)

var (
	contextAttributeTypes = []domain.ContextAttributeType{domain.AttributeNumber, domain.AttributeString, domain.AttributeBoolean, domain.AttributeNumberList, domain.AttributeStringList}
	pathPattern           = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]*(\.[a-zA-Z][a-zA-Z0-9]*)*$`)
	partPattern           = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]*$`)
	reservedWords         = []string{"and", "or", "not", "in", "one", "all", "of", "segment", "true", "false"}
)

type ContextAttributeDomainService struct {
	attributes   port.ContextAttributeRepository
	projects     port.ProjectRepository
	environments port.EnvironmentRepository
	flags        port.FlagRepository
	segments     port.SegmentRepository
	engine       port.EvaluationEngine
	now          func() time.Time
}

type inferredAttribute struct {
	path          string
	attributeType domain.ContextAttributeType
	reason        string
}

func NewContextAttributeDomainService(attributes port.ContextAttributeRepository, projects port.ProjectRepository, environments port.EnvironmentRepository, flags port.FlagRepository, segments port.SegmentRepository, engine port.EvaluationEngine) *ContextAttributeDomainService {
	return &ContextAttributeDomainService{attributes: attributes, projects: projects, environments: environments, flags: flags, segments: segments, engine: engine, now: time.Now}
}

func (s *ContextAttributeDomainService) List(ctx context.Context, query domain.ListContextAttributesQuery) (domain.Page[domain.ContextAttribute], error) {
	return s.attributes.FindPageByProject(ctx, query.ProjectId, query.Page)
}

func (s *ContextAttributeDomainService) Create(ctx context.Context, command domain.CreateContextAttributeCommand) (domain.ContextAttribute, error) {
	if problem := pathProblem(command.Path); problem != "" {
		return domain.ContextAttribute{}, fmt.Errorf("%w: %s", domain.ErrInvalidInput, problem)
	}
	allowedValues, err := validateAttribute(command.Type, command.AllowedValues, command.Identifier)
	if err != nil {
		return domain.ContextAttribute{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.ContextAttribute{}, err
	}
	declared, err := s.lockDeclared(ctx, command.ProjectId)
	if err != nil {
		return domain.ContextAttribute{}, err
	}
	if err := checkPathFree(command.Path, declared); err != nil {
		return domain.ContextAttribute{}, err
	}
	return s.attributes.Create(ctx, domain.ContextAttribute{
		ProjectId:     command.ProjectId,
		Path:          command.Path,
		Type:          command.Type,
		Description:   command.Description,
		AllowedValues: allowedValues,
		Identifier:    command.Identifier,
		Version:       1,
		CreatedBy:     command.UserId,
		CreatedAt:     s.now(),
	})
}

func (s *ContextAttributeDomainService) Import(ctx context.Context, command domain.ImportContextAttributesCommand) (domain.ContextAttributeImport, error) {
	declared, err := s.lockDeclared(ctx, command.ProjectId)
	if err != nil {
		return domain.ContextAttributeImport{}, err
	}
	result := domain.ContextAttributeImport{Added: []domain.ContextAttribute{}, Skipped: []domain.SkippedAttribute{}}
	now := s.now()
	for _, found := range inferAttributes("", command.Sample) {
		if found.reason == "" {
			if err := checkPathFree(found.path, declared); err != nil {
				found.reason = err.Error()
			}
		}
		if found.reason != "" {
			result.Skipped = append(result.Skipped, domain.SkippedAttribute{Path: found.path, Reason: found.reason})
			continue
		}
		created, err := s.attributes.Create(ctx, domain.ContextAttribute{
			ProjectId: command.ProjectId,
			Path:      found.path,
			Type:      found.attributeType,
			Version:   1,
			CreatedBy: command.UserId,
			CreatedAt: now,
		})
		if err != nil {
			return domain.ContextAttributeImport{}, err
		}
		declared = append(declared, created)
		result.Added = append(result.Added, created)
	}
	return result, nil
}

func (s *ContextAttributeDomainService) Update(ctx context.Context, command domain.UpdateContextAttributeCommand) (domain.ContextAttribute, error) {
	stored, err := s.attributes.FindById(ctx, command.ProjectId, command.AttributeId)
	if err != nil {
		return domain.ContextAttribute{}, err
	}
	if stored.Version != command.Version {
		return domain.ContextAttribute{}, domain.ErrAttributeChanged
	}
	allowedValues, err := validateAttribute(command.Type, command.AllowedValues, command.Identifier)
	if err != nil {
		return domain.ContextAttribute{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.ContextAttribute{}, err
	}
	updated, err := s.attributes.Update(ctx, domain.ContextAttribute{
		Id:            command.AttributeId,
		ProjectId:     command.ProjectId,
		Type:          command.Type,
		Description:   command.Description,
		AllowedValues: allowedValues,
		Identifier:    command.Identifier,
		Version:       command.Version,
		UpdatedBy:     &command.UserId,
	})
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ContextAttribute{}, domain.ErrAttributeChanged
	}
	return updated, err
}

func (s *ContextAttributeDomainService) Delete(ctx context.Context, command domain.DeleteContextAttributeCommand) (domain.ContextAttribute, error) {
	return s.attributes.Delete(ctx, command.ProjectId, command.AttributeId, command.UserId)
}

func (s *ContextAttributeDomainService) ListFlags(ctx context.Context, query domain.ListContextAttributeFlagsQuery) (domain.Page[domain.FlagRef], error) {
	attribute, err := s.attributes.FindById(ctx, query.Access.ProjectId, query.AttributeId)
	if err != nil {
		return domain.Page[domain.FlagRef]{}, err
	}
	environments, err := s.environments.FindByProject(ctx, query.Access.ProjectId)
	if err != nil {
		return domain.Page[domain.FlagRef]{}, err
	}
	environmentIds, environmentKeys, err := readableEnvironments(query.Access, environments)
	if err != nil {
		return domain.Page[domain.FlagRef]{}, err
	}
	if len(environmentIds) == 0 {
		return domain.Page[domain.FlagRef]{Items: []domain.FlagRef{}}, nil
	}
	usingSegments, err := s.segmentKeysUsingPath(ctx, query.Access.ProjectId, attribute.Path)
	if err != nil {
		return domain.Page[domain.FlagRef]{}, err
	}
	segmentTexts := make([]string, 0, len(usingSegments))
	for _, key := range usingSegments {
		segmentTexts = append(segmentTexts, segmentText(key))
	}
	flags, err := s.flags.FindByAttributeText(ctx, environmentIds, attribute.Path, segmentTexts, query.Page)
	if err != nil {
		return domain.Page[domain.FlagRef]{}, err
	}
	refs := make([]domain.FlagRef, 0, len(flags.Items))
	for _, flag := range flags.Items {
		uses, err := s.usesPath(ctx, flag, attribute.Path, usingSegments)
		if err != nil {
			return domain.Page[domain.FlagRef]{}, err
		}
		if uses {
			refs = append(refs, domain.FlagRef{Id: flag.Id, Key: flag.Key, Name: flag.Name, EnvironmentId: flag.EnvironmentId, EnvironmentKey: environmentKeys[flag.EnvironmentId]})
		}
	}
	return domain.Page[domain.FlagRef]{Items: refs, NextCursor: flags.NextCursor}, nil
}

func (s *ContextAttributeDomainService) ListSegments(ctx context.Context, query domain.ListContextAttributeSegmentsQuery) (domain.Page[domain.Segment], error) {
	attribute, err := s.attributes.FindById(ctx, query.ProjectId, query.AttributeId)
	if err != nil {
		return domain.Page[domain.Segment]{}, err
	}
	return s.segmentsUsingPath(ctx, query.ProjectId, attribute.Path, query.Page)
}

func (s *ContextAttributeDomainService) Check(ctx context.Context, query domain.CheckRulesQuery) ([]domain.RuleCheck, error) {
	if len(query.Expressions) == 0 || len(query.Expressions) > maxFlagRules {
		return nil, fmt.Errorf("%w: expressions must hold 1 to %d rules", domain.ErrInvalidInput, maxFlagRules)
	}
	attributes, err := s.attributes.FindByProject(ctx, query.ProjectId)
	if err != nil {
		return nil, err
	}
	declared := make(map[string]domain.ContextAttribute, len(attributes))
	for _, attribute := range attributes {
		declared[attribute.Path] = attribute
	}
	checks := make([]domain.RuleCheck, len(query.Expressions))
	inspections := make([]domain.RuleInspection, len(query.Expressions))
	var keys []string
	for i, expression := range query.Expressions {
		trimmed := strings.TrimSpace(expression)
		if trimmed == "" {
			continue
		}
		inspection, err := s.engine.Inspect(ctx, trimmed)
		switch {
		case errors.Is(err, domain.ErrInvalidRule):
			checks[i].Err = err
		case err != nil:
			return nil, err
		default:
			inspections[i] = inspection
			keys = append(keys, inspection.Segments...)
		}
	}
	segments := map[string]bool{}
	if len(keys) > 0 {
		slices.Sort(keys)
		found, err := s.segments.FindByKeys(ctx, query.ProjectId, slices.Compact(keys))
		if err != nil {
			return nil, err
		}
		for _, segment := range found {
			segments[segment.Key] = true
		}
	}
	for i := range checks {
		checks[i].Warnings = ruleWarnings(inspections[i], declared, segments)
	}
	return checks, nil
}

func (s *ContextAttributeDomainService) lockDeclared(ctx context.Context, projectId uint64) ([]domain.ContextAttribute, error) {
	if _, err := s.projects.LockById(ctx, projectId); err != nil {
		return nil, err
	}
	return s.attributes.FindByProject(ctx, projectId)
}

func (s *ContextAttributeDomainService) segmentKeysUsingPath(ctx context.Context, projectId uint64, path string) ([]string, error) {
	keys := []string{}
	page := domain.PageRequest{Limit: domain.MaxPageLimit}
	for {
		segments, err := s.segmentsUsingPath(ctx, projectId, path, page)
		if err != nil {
			return nil, err
		}
		for _, segment := range segments.Items {
			keys = append(keys, segment.Key)
		}
		if segments.NextCursor == nil {
			return keys, nil
		}
		page.Cursor = *segments.NextCursor
	}
}

func (s *ContextAttributeDomainService) segmentsUsingPath(ctx context.Context, projectId uint64, path string, page domain.PageRequest) (domain.Page[domain.Segment], error) {
	segments, err := s.segments.FindByAttributeText(ctx, projectId, path, page)
	if err != nil {
		return domain.Page[domain.Segment]{}, err
	}
	using := make([]domain.Segment, 0, len(segments.Items))
	for _, segment := range segments.Items {
		inspection, err := s.engine.Inspect(ctx, segment.Expression)
		if errors.Is(err, domain.ErrInvalidRule) {
			continue
		}
		if err != nil {
			return domain.Page[domain.Segment]{}, err
		}
		if comparesPath(inspection, path) {
			using = append(using, segment)
		}
	}
	return domain.Page[domain.Segment]{Items: using, NextCursor: segments.NextCursor}, nil
}

func (s *ContextAttributeDomainService) usesPath(ctx context.Context, flag domain.Flag, path string, usingSegments []string) (bool, error) {
	if flag.Rollout != nil && flag.Rollout.Config.Attribute == path {
		return true, nil
	}
	for _, rule := range flag.Rules {
		if rule.Expression == nil {
			continue
		}
		inspection, err := s.engine.Inspect(ctx, *rule.Expression)
		if errors.Is(err, domain.ErrInvalidRule) {
			continue
		}
		if err != nil {
			return false, err
		}
		if comparesPath(inspection, path) || slices.ContainsFunc(inspection.Segments, func(key string) bool { return slices.Contains(usingSegments, key) }) {
			return true, nil
		}
	}
	return false, nil
}

func comparesPath(inspection domain.RuleInspection, path string) bool {
	return slices.ContainsFunc(inspection.Attributes, func(attribute domain.RuleAttribute) bool { return attribute.Path == path })
}

func ruleWarnings(inspection domain.RuleInspection, declared map[string]domain.ContextAttribute, segments map[string]bool) []domain.RuleWarning {
	warnings := []domain.RuleWarning{}
	add := func(code domain.RuleWarningCode, path string, message string) {
		warning := domain.RuleWarning{Code: code, Path: path, Message: message}
		if !slices.Contains(warnings, warning) {
			warnings = append(warnings, warning)
		}
	}
	for _, use := range inspection.Attributes {
		attribute, ok := declared[use.Path]
		switch {
		case !ok:
			add(domain.RuleWarningUnknownAttribute, use.Path, fmt.Sprintf("%s isn't a declared attribute", use.Path))
		case attribute.Type != use.Type:
			add(domain.RuleWarningWrongType, use.Path, fmt.Sprintf("%s is a %s, but the rule compares it as a %s", use.Path, attribute.Type, use.Type))
		case len(attribute.AllowedValues) > 0:
			for _, value := range use.Values {
				if text, ok := value.(string); ok && !slices.Contains(attribute.AllowedValues, text) {
					add(domain.RuleWarningUnexpectedValue, use.Path, fmt.Sprintf("%q isn't an allowed value of %s", text, use.Path))
				}
			}
		}
	}
	for _, key := range inspection.Segments {
		if !segments[key] {
			add(domain.RuleWarningUnknownSegment, key, fmt.Sprintf("%q isn't a segment", key))
		}
	}
	return warnings
}

func validateAttribute(attributeType domain.ContextAttributeType, allowedValues []string, identifier bool) ([]string, error) {
	if !slices.Contains(contextAttributeTypes, attributeType) {
		return nil, fmt.Errorf("%w: type must be NUMBER, STRING, BOOLEAN, NUMBER_LIST or STRING_LIST", domain.ErrInvalidInput)
	}
	if identifier && attributeType != domain.AttributeString && attributeType != domain.AttributeNumber {
		return nil, fmt.Errorf("%w: only STRING and NUMBER attributes can be identifiers", domain.ErrInvalidInput)
	}
	if len(allowedValues) == 0 {
		return nil, nil
	}
	if attributeType != domain.AttributeString && attributeType != domain.AttributeStringList {
		return nil, fmt.Errorf("%w: only STRING and STRING_LIST attributes can have allowed_values", domain.ErrInvalidInput)
	}
	if len(allowedValues) > maxAllowedValues {
		return nil, fmt.Errorf("%w: allowed_values holds at most %d values", domain.ErrInvalidInput, maxAllowedValues)
	}
	for i, value := range allowedValues {
		if value == "" || utf8.RuneCountInString(value) > maxAllowedValueLength {
			return nil, fmt.Errorf("%w: each allowed value must be 1 to %d characters", domain.ErrInvalidInput, maxAllowedValueLength)
		}
		if slices.Contains(allowedValues[:i], value) {
			return nil, fmt.Errorf("%w: allowed value %q is repeated", domain.ErrInvalidInput, value)
		}
	}
	return allowedValues, nil
}

func pathProblem(path string) string {
	switch {
	case len(path) > maxPathLength:
		return fmt.Sprintf("path must be at most %d characters", maxPathLength)
	case !pathPattern.MatchString(path):
		return "path must be dot-separated parts of letters and digits, each starting with a letter"
	}
	for part := range strings.SplitSeq(path, ".") {
		if slices.Contains(reservedWords, part) {
			return fmt.Sprintf("path %q uses the reserved word %q", path, part)
		}
	}
	return ""
}

func checkPathFree(path string, declared []domain.ContextAttribute) error {
	for _, attribute := range declared {
		if attribute.Path == path {
			return domain.ErrAttributePathTaken
		}
		if strings.HasPrefix(attribute.Path, path+".") || strings.HasPrefix(path, attribute.Path+".") {
			return fmt.Errorf("%w: %s", domain.ErrAttributePathConflict, attribute.Path)
		}
	}
	if len(declared) >= maxContextAttributes {
		return fmt.Errorf("%w: a project has at most %d", domain.ErrTooManyAttributes, maxContextAttributes)
	}
	return nil
}

func inferAttributes(prefix string, object map[string]any) []inferredAttribute {
	found := []inferredAttribute{}
	for _, key := range slices.Sorted(maps.Keys(object)) {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		if !partPattern.MatchString(key) {
			found = append(found, inferredAttribute{path: path, reason: "each path part must be letters and digits, starting with a letter"})
			continue
		}
		if len(path) > maxPathLength {
			found = append(found, inferredAttribute{path: path, reason: fmt.Sprintf("path must be at most %d characters", maxPathLength)})
			continue
		}
		switch value := object[key].(type) {
		case map[string]any:
			found = append(found, inferAttributes(path, value)...)
		case string:
			found = append(found, inferredAttribute{path: path, attributeType: domain.AttributeString, reason: pathProblem(path)})
		case float64:
			found = append(found, inferredAttribute{path: path, attributeType: domain.AttributeNumber, reason: pathProblem(path)})
		case []any:
			attributeType, reason := listType(value)
			if reason == "" {
				reason = pathProblem(path)
			}
			found = append(found, inferredAttribute{path: path, attributeType: attributeType, reason: reason})
		case bool:
			found = append(found, inferredAttribute{path: path, attributeType: domain.AttributeBoolean, reason: pathProblem(path)})
		case nil:
			found = append(found, inferredAttribute{path: path, reason: "null has no type"})
		}
	}
	return found
}

func listType(values []any) (domain.ContextAttributeType, string) {
	if len(values) == 0 {
		return "", "an empty array has no type"
	}
	var attributeType domain.ContextAttributeType
	for _, value := range values {
		var valueType domain.ContextAttributeType
		switch value.(type) {
		case string:
			valueType = domain.AttributeStringList
		case float64:
			valueType = domain.AttributeNumberList
		default:
			return "", "an array must hold only strings or only numbers"
		}
		if attributeType != "" && valueType != attributeType {
			return "", "an array must hold only strings or only numbers"
		}
		attributeType = valueType
	}
	return attributeType, ""
}
