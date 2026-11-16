package domain

type PageRequest struct {
	Cursor uint64
	Limit  int
}

type SignInQuery struct {
	Email    string
	Password string
	Ip       string
}

type GetTotpStatusQuery struct {
	UserId uint64
}

type GetAccountDeletionQuery struct {
	UserId uint64
}

type RefreshTokenQuery struct {
	RefreshToken string
}

type VerifyAccessTokenQuery struct {
	AccessToken string
}

type VerifyApiKeyQuery struct {
	Key string
}

type EvaluateQuery struct {
	Rule string
	Data map[string]any
}

type GetTargetQuery struct {
	UserId         uint64
	ApiKey         *AuthenticatedApiKey
	ProjectKey     string
	EnvironmentId  uint64
	EnvironmentKey string
}

type AuthorizeQuery struct {
	Access   Access
	Action   string
	Resource string
}

type ListProjectAccessQuery struct {
	UserId uint64
}

type ListProjectsQuery struct {
	UserId uint64
	Page   PageRequest
}

type ListEnvironmentsQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type ListFlagsQuery struct {
	EnvironmentId uint64
	Filter        FlagFilter
	Page          PageRequest
}

type ListFlagTagsQuery struct {
	EnvironmentId uint64
}

type GetFlagQuery struct {
	EnvironmentId uint64
	FlagId        uint64
}

type GetSdkTokensQuery struct {
	ProjectKey     string
	EnvironmentKey string
	ApiKeyId       uint64
	UserId         uint64
}

type GetSdkStateQuery struct {
	ProjectKey     string
	EnvironmentKey string
	EnvironmentId  uint64
}

type TestFlagQuery struct {
	ProjectId     uint64
	EnvironmentId uint64
	FlagId        uint64
	Data          map[string]any
}

type ListFlagVersionsQuery struct {
	EnvironmentId uint64
	FlagId        uint64
	Page          PageRequest
}

type ListProjectAuditEventsQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type ListOrganizationAuditEventsQuery struct {
	OrganizationId uint64
	Page           PageRequest
}

type CompareFlagsQuery struct {
	Access              Access
	EnvironmentId       uint64
	SourceEnvironmentId uint64
	Differs             bool
	Page                PageRequest
}

type ListInvitationsQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type ListInvitationRolesQuery struct {
	Access Access
	Page   PageRequest
}

type ListMembersQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type ListPoliciesQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type ListRolloutStrategiesQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type ListContextAttributesQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type ListContextAttributeFlagsQuery struct {
	Access      Access
	AttributeId uint64
	Page        PageRequest
}

type ListContextAttributeSegmentsQuery struct {
	ProjectId   uint64
	AttributeId uint64
	Page        PageRequest
}

type CheckRulesQuery struct {
	ProjectId   uint64
	Expressions []string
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

type ListSegmentsQuery struct {
	ProjectId uint64
	Page      PageRequest
}

type ListSegmentFlagsQuery struct {
	Access    Access
	SegmentId uint64
	Page      PageRequest
}

type ListChangeRequestsQuery struct {
	Access        Access
	Status        ChangeRequestStatus
	EnvironmentId *uint64
	Page          PageRequest
}

type GetChangeRequestQuery struct {
	Access          Access
	ChangeRequestId uint64
}

type CheckOAuthAuthorizationQuery struct {
	ClientId            string
	RedirectUri         string
	ResponseType        string
	CodeChallenge       string
	CodeChallengeMethod string
}

type VerifyOAuthTokenQuery struct {
	Token string
}

type ListOAuthGrantsQuery struct {
	UserId uint64
	Page   PageRequest
}
