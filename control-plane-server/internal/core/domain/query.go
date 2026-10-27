package domain

type PageRequest struct {
	Cursor uint64
	Limit  int
}

type SignInQuery struct {
	Email    string
	Password string
}

type RefreshTokenQuery struct {
	RefreshToken string
}

type VerifyAccessTokenQuery struct {
	AccessToken string
}

type EvaluateQuery struct {
	Rule string
	Data map[string]any
}

type AuthorizeQuery struct {
	UserId    uint64
	ProjectId uint64
	Action    string
	Resource  string
}

type ListProjectAccessQuery struct {
	UserId uint64
}

type GetProjectAccessQuery struct {
	UserId    uint64
	ProjectId uint64
}

type ListProjectsQuery struct {
	UserId uint64
	Page   PageRequest
}

type GetProjectQuery struct {
	ProjectKey string
}

type ListEnvironmentsQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type GetEnvironmentQuery struct {
	ProjectId     uint64
	EnvironmentId uint64
}

type ListFlagsQuery struct {
	EnvironmentId uint64
	Page          PageRequest
}

type GetFlagQuery struct {
	EnvironmentId uint64
	FlagId        uint64
}

type ListInvitationsQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type ListMembersQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type ListPoliciesQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type ListRolesQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type ListApiKeysQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type ListUserApiKeysQuery struct {
	UserId uint64
	Page   PageRequest
}

type AuthorizeOrganizationQuery struct {
	UserId         uint64
	OrganizationId uint64
	Action         string
}

type ListOrganizationsQuery struct {
	UserId uint64
	Page   PageRequest
}

type GetOrganizationQuery struct {
	OrganizationKey string
}

type ListOrganizationProjectsQuery struct {
	UserId         uint64
	OrganizationId uint64
	Page           PageRequest
}

type ListOrganizationMembersQuery struct {
	OrganizationId uint64
	Page           PageRequest
}

type ListOrganizationInvitationsQuery struct {
	OrganizationId uint64
	Page           PageRequest
}
