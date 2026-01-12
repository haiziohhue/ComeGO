package common

import (
	"ComeGO/pkg/def"

	"github.com/google/uuid"
)

type TemplateUserStore struct {
	user map[string]*def.User
}

func (t TemplateUserStore) GetUser(session string) (def.User, error) {
	return *t.user[session], nil
}

func (t TemplateUserStore) SetUser(user def.User) (string, error) {
	uid := uuid.NewString()
	t.user[uid] = &user
	return uid, nil
}

func (t TemplateUserStore) RefreshToken(session string) {
}

func (t TemplateUserStore) GetRole(session string) ([]string, error) {
	return []string{}, nil
}
