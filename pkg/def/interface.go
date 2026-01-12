package def

type UserStore interface {
	GetUser(session string) (User, error)
	SetUser(user User) (string, error)
	RefreshToken(session string)
	GetRole(session string) ([]string, error)
}
