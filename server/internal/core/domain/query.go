package domain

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

type CurrentUserQuery struct {
	UserId uint64
}
