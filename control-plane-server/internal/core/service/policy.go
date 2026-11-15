package service

import (
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const (
	maxStatements       = 20
	maxStatementEntries = 20
	maxActionLength     = 128
	maxResourceLength   = 160
)

var (
	actionPattern   = regexp.MustCompile(`^(\*|[a-z_*]+:[a-z_*]+)$`)
	resourcePattern = regexp.MustCompile(`^(\*|project/[A-Za-z0-9_*-]+(/environment/[a-z0-9_*-]+)?)$`)
)

type PolicyDomainService struct {
	policies port.PolicyRepository
	now      func() time.Time
}

func NewPolicyDomainService(policies port.PolicyRepository) *PolicyDomainService {
	return &PolicyDomainService{policies: policies, now: time.Now}
}

func (s *PolicyDomainService) List(ctx context.Context, query domain.ListPoliciesQuery) (domain.Page[domain.Policy], error) {
	return s.policies.FindByProject(ctx, query.ProjectId, query.Page)
}

func (s *PolicyDomainService) Create(ctx context.Context, command domain.CreatePolicyCommand) (domain.Policy, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Policy{}, err
	}
	if err := validatePolicyDocument(command.Document, command.ProjectKey); err != nil {
		return domain.Policy{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.Policy{}, err
	}
	if err := s.checkNameFree(ctx, command.ProjectId, 0, name); err != nil {
		return domain.Policy{}, err
	}
	return s.policies.Create(ctx, domain.Policy{
		ProjectId:   &command.ProjectId,
		Name:        name,
		Description: command.Description,
		Document:    command.Document,
		CreatedBy:   &command.UserId,
		CreatedAt:   s.now(),
	})
}

func (s *PolicyDomainService) Update(ctx context.Context, command domain.UpdatePolicyCommand) (domain.Policy, error) {
	stored, err := s.findCustomPolicy(ctx, command.ProjectId, command.PolicyId)
	if err != nil {
		return domain.Policy{}, err
	}
	if stored.Version != command.Version {
		return domain.Policy{}, domain.ErrPolicyChanged
	}
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Policy{}, err
	}
	if err := validatePolicyDocument(command.Document, command.ProjectKey); err != nil {
		return domain.Policy{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.Policy{}, err
	}
	if err := s.checkNameFree(ctx, command.ProjectId, command.PolicyId, name); err != nil {
		return domain.Policy{}, err
	}
	updated, err := s.policies.Update(ctx, domain.Policy{
		Id:          command.PolicyId,
		ProjectId:   &command.ProjectId,
		Name:        name,
		Description: command.Description,
		Document:    command.Document,
		Version:     command.Version,
		UpdatedBy:   &command.UserId,
	})
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Policy{}, domain.ErrPolicyChanged
	}
	return updated, err
}

func (s *PolicyDomainService) Delete(ctx context.Context, command domain.DeletePolicyCommand) (domain.Policy, error) {
	policy, err := s.findCustomPolicy(ctx, command.ProjectId, command.PolicyId)
	if err != nil {
		return domain.Policy{}, err
	}
	inUse, err := s.policies.IsInUse(ctx, command.PolicyId)
	if err != nil {
		return domain.Policy{}, err
	}
	if inUse {
		return domain.Policy{}, domain.ErrPolicyInUse
	}
	if err := s.policies.Delete(ctx, command.ProjectId, command.PolicyId, command.UserId); err != nil {
		return domain.Policy{}, err
	}
	return policy, nil
}

func (s *PolicyDomainService) findCustomPolicy(ctx context.Context, projectId uint64, policyId uint64) (domain.Policy, error) {
	policies, err := s.policies.FindByIds(ctx, projectId, []uint64{policyId})
	if err != nil {
		return domain.Policy{}, err
	}
	if len(policies) == 0 {
		return domain.Policy{}, domain.ErrNotFound
	}
	policy := policies[0]
	if policy.ProjectId == nil {
		return domain.Policy{}, fmt.Errorf("%w: built-in policies are read-only", domain.ErrForbidden)
	}
	return policy, nil
}

func (s *PolicyDomainService) checkNameFree(ctx context.Context, projectId uint64, policyId uint64, name string) error {
	existing, err := s.policies.FindByName(ctx, projectId, name)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return nil
	case err != nil:
		return err
	case existing.Id != policyId:
		return domain.ErrPolicyNameTaken
	}
	return nil
}

func validatePolicyDocument(document domain.PolicyDocument, projectKey string) error {
	if document.Schema != domain.PolicySchema {
		return fmt.Errorf("%w: document schema must be %s", domain.ErrInvalidInput, domain.PolicySchema)
	}
	if len(document.Statements) == 0 || len(document.Statements) > maxStatements {
		return fmt.Errorf("%w: a document has 1 to %d statements", domain.ErrInvalidInput, maxStatements)
	}
	for i, statement := range document.Statements {
		if err := validateStatement(statement, projectKey); err != nil {
			return fmt.Errorf("%w: statement %d: %s", domain.ErrInvalidInput, i+1, err)
		}
	}
	return nil
}

func validateStatement(statement domain.Statement, projectKey string) error {
	if statement.Effect != domain.ALLOW && statement.Effect != domain.DENY {
		return fmt.Errorf("effect must be %s or %s", domain.ALLOW, domain.DENY)
	}
	if len(statement.Actions) == 0 || len(statement.Actions) > maxStatementEntries {
		return fmt.Errorf("a statement has 1 to %d actions", maxStatementEntries)
	}
	if len(statement.Resources) == 0 || len(statement.Resources) > maxStatementEntries {
		return fmt.Errorf("a statement has 1 to %d resources", maxStatementEntries)
	}
	for _, resource := range statement.Resources {
		if len(resource) > maxResourceLength || !resourcePattern.MatchString(resource) {
			return fmt.Errorf("invalid resource %q", resource)
		}
		if resource != "*" && !matches(strings.Split(resource, "/")[1], projectKey) {
			return fmt.Errorf("resource %q is outside the project", resource)
		}
	}
	for _, action := range statement.Actions {
		if len(action) > maxActionLength || !actionPattern.MatchString(action) {
			return fmt.Errorf("invalid action %q", action)
		}
		if !appliesToAny(action, statement.Resources) {
			return fmt.Errorf("action %q matches no action that applies to the statement's resources", action)
		}
	}
	return nil
}

func appliesToAny(action string, resources []string) bool {
	for name, resourceType := range domain.ActionResourceTypes {
		if !matches(action, name) {
			continue
		}
		for _, resource := range resources {
			if resourceType == domain.ENVIRONMENT || domain.ParentResource(resource) == "" {
				return true
			}
		}
	}
	return false
}

func decide(access domain.Access, action string, resource string) error {
	_, _, err := judge(access, action, resource)
	return err
}

func readableEnvironments(access domain.Access, environments []domain.Environment) ([]uint64, map[uint64]string, error) {
	ids := make([]uint64, 0, len(environments))
	keys := make(map[uint64]string, len(environments))
	for _, environment := range environments {
		err := decide(access, domain.EnvironmentRead, domain.EnvironmentResource(access.ProjectKey, environment.Key))
		if errors.Is(err, domain.ErrForbidden) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		ids = append(ids, environment.Id)
		keys[environment.Id] = environment.Key
	}
	return ids, keys, nil
}

func judge(access domain.Access, action string, resource string) (string, *domain.Statement, error) {
	if access.Owner {
		return "owner", nil, nil
	}
	denied := fmt.Errorf("%w: %s", domain.ErrForbidden, action)
	if _, catalogued := domain.ActionResourceTypes[action]; !catalogued {
		return "action not in catalog", nil, denied
	}
	var allowedBy *domain.Statement
	for _, document := range access.Documents {
		if document.Schema != domain.PolicySchema {
			return "unsupported policy schema", nil, fmt.Errorf("unsupported policy schema %q", document.Schema)
		}
		for i := range document.Statements {
			statement := &document.Statements[i]
			if !slices.ContainsFunc(statement.Actions, func(pattern string) bool { return matches(pattern, action) }) ||
				!slices.ContainsFunc(statement.Resources, func(pattern string) bool { return covers(pattern, resource) }) {
				continue
			}
			if statement.Effect == domain.DENY {
				return "matched DENY", statement, denied
			}
			if allowedBy == nil && statement.Effect == domain.ALLOW {
				allowedBy = statement
			}
		}
	}
	if allowedBy == nil {
		return "no matching ALLOW", nil, denied
	}
	return "matched ALLOW", allowedBy, nil
}

func readable(accesses []domain.Access) ([]domain.Access, error) {
	kept := make([]domain.Access, 0, len(accesses))
	for _, access := range accesses {
		err := decide(access, domain.ProjectRead, domain.ProjectResource(access.ProjectKey))
		if errors.Is(err, domain.ErrForbidden) {
			continue
		}
		if err != nil {
			return nil, err
		}
		kept = append(kept, access)
	}
	return kept, nil
}

func actionResources(projectKey string, action string, environments []domain.Environment) []string {
	if domain.ActionResourceTypes[action] != domain.ENVIRONMENT {
		return []string{domain.ProjectResource(projectKey)}
	}
	resources := []string{domain.EnvironmentResource(projectKey, "*")}
	for _, environment := range environments {
		resources = append(resources, domain.EnvironmentResource(projectKey, environment.Key))
	}
	return resources
}

func covers(pattern string, resource string) bool {
	for ; resource != ""; resource = domain.ParentResource(resource) {
		if matches(pattern, resource) {
			return true
		}
	}
	return false
}

func matches(pattern string, value string) bool {
	if pattern == "*" {
		return true
	}
	matched, err := path.Match(pattern, value)
	return err == nil && matched
}
