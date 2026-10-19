package domain

type SignInQuery struct {
	Email    string
	Password string
}

type EvaluateQuery struct {
	Rule string
	Data map[string]any
}
