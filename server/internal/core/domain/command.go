package domain

type SignUpCommand struct {
	Name     string
	Email    string
	Password string
}

type GoogleSignInCommand struct {
	IdToken string
}
