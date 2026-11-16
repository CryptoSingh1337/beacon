package domain

import "errors"

var (
	ErrInvalidRule               = errors.New("invalid rule")
	ErrInvalidData               = errors.New("data does not fit rule")
	ErrInvalidInput              = errors.New("invalid input")
	ErrNotFound                  = errors.New("not found")
	ErrEmailTaken                = errors.New("email is already registered")
	ErrInvalidCredentials        = errors.New("invalid email or password")
	ErrInvalidToken              = errors.New("invalid or expired token")
	ErrUserLocked                = errors.New("account is locked")
	ErrEmailNotVerified          = errors.New("email is not verified")
	ErrTooManyAttempts           = errors.New("too many failed sign-in attempts, try again later")
	ErrForbidden                 = errors.New("permission denied")
	ErrEnvironmentKeyTaken       = errors.New("an environment with this key already exists in the project")
	ErrEnvironmentChanged        = errors.New("environment was changed since you read it")
	ErrEnvironmentProtected      = errors.New("environment is protected: turn protection off before deleting it")
	ErrChangeRequestNotPending   = errors.New("change request is no longer pending")
	ErrChangeRequestPending      = errors.New("a change request is already pending")
	ErrAlreadyMember             = errors.New("user is already a member of the project")
	ErrInvitationPending         = errors.New("an invitation to this email is already pending")
	ErrTooManyInvitations        = errors.New("too many invitation emails, try again later")
	ErrLastOwner                 = errors.New("a project must keep at least one owner")
	ErrFlagKeyTaken              = errors.New("a flag with this key already exists in the environment")
	ErrFlagChanged               = errors.New("flag was changed since you read it")
	ErrFlagArchived              = errors.New("flag is archived")
	ErrFlagEnabled               = errors.New("turn it off before archiving it")
	ErrFlagTypeDiffers           = errors.New("the flag has another type in the target environment")
	ErrRoleNameTaken             = errors.New("a role with this name already exists in the project")
	ErrPolicyNameTaken           = errors.New("a policy with this name already exists in the project")
	ErrPolicyChanged             = errors.New("policy was changed since you read it")
	ErrRoleChanged               = errors.New("role was changed since you read it")
	ErrMemberChanged             = errors.New("member was changed since you read it")
	ErrRoleInUse                 = errors.New("role is held by a member or offered by a pending invitation")
	ErrPolicyInUse               = errors.New("policy is held by a role")
	ErrAlreadyOrganizationMember = errors.New("user is already a member of the organization")
	ErrLastOrganizationOwner     = errors.New("an organization must keep at least one owner")
	ErrAttributePathTaken        = errors.New("an attribute with this path already exists in the project")
	ErrAttributePathConflict     = errors.New("attribute path overlaps a declared attribute")
	ErrAttributeChanged          = errors.New("attribute was changed since you read it")
	ErrTooManyAttributes         = errors.New("too many attributes")
	ErrRolloutStrategyNameTaken  = errors.New("a rollout strategy with this name already exists in the project")
	ErrRolloutStrategyChanged    = errors.New("rollout strategy was changed since you read it")
	ErrSegmentKeyTaken           = errors.New("a segment with this key already exists in the project")
	ErrSegmentChanged            = errors.New("segment was changed since you read it")
	ErrSegmentInUse              = errors.New("segment is used by a flag: remove it from the flag's rules first")
	ErrTotpEnabled               = errors.New("TOTP is already on")
	ErrTotpDisabled              = errors.New("TOTP is off")
	ErrTooManyCodeAttempts       = errors.New("too many wrong codes, try again later")
	ErrIdentityLinked            = errors.New("this identity is already linked to an account")
	ErrAccountChanged            = errors.New("account was changed during sign-in, try again")
	ErrConcurrentChange          = errors.New("a concurrent change got in the way, try again")
	ErrDatabaseBusy              = errors.New("the database is busy, try again later")
	ErrDatabaseUnreachable       = errors.New("the database is unreachable")
	ErrDistributionUnreachable   = errors.New("the distribution plane is unreachable")
	ErrDistributionDisabled      = errors.New("flag distribution is disabled")
)

type OAuthError struct {
	Code        string
	Description string
}

func (e OAuthError) Error() string {
	return e.Code + ": " + e.Description
}

const (
	OAuthInvalidRequest        = "invalid_request"
	OAuthInvalidClient         = "invalid_client"
	OAuthInvalidGrant          = "invalid_grant"
	OAuthUnsupportedGrantType  = "unsupported_grant_type"
	OAuthInvalidTarget         = "invalid_target"
	OAuthInvalidRedirectUri    = "invalid_redirect_uri"
	OAuthInvalidClientMetadata = "invalid_client_metadata"
)
