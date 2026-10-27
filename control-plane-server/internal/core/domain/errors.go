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
	ErrAlreadyMember             = errors.New("user is already a member of the project")
	ErrInvitationPending         = errors.New("an invitation to this email is already pending")
	ErrLastOwner                 = errors.New("a project must keep at least one owner")
	ErrFlagKeyTaken              = errors.New("a flag with this key already exists in the environment")
	ErrFlagChanged               = errors.New("flag was changed since you read it")
	ErrRoleNameTaken             = errors.New("a role with this name already exists in the project")
	ErrPolicyNameTaken           = errors.New("a policy with this name already exists in the project")
	ErrPolicyChanged             = errors.New("policy was changed since you read it")
	ErrRoleInUse                 = errors.New("role is held by a member or offered by a pending invitation")
	ErrAlreadyOrganizationMember = errors.New("user is already a member of the organization")
	ErrLastOrganizationOwner     = errors.New("an organization must keep at least one owner")
)
