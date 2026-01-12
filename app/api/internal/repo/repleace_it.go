package repo

import (
	"ComeGO/pkg/anno"
	"ComeGO/pkg/common"
	"ComeGO/pkg/def"

	"github.com/google/wire"
)

// UserStoreTempImpl 临时实现 需要后续替换为正式的用户库, 实现def.UserStore
type UserStoreTempImpl struct {
	anno.Anno
	def.UserStore
}

func (u UserStoreTempImpl) Provider() wire.ProviderSet {
	return wire.NewSet(
		NewUserStoreTempImpl,
	)
}
func NewUserStoreTempImpl() def.UserStore {
	return common.TemplateUserStore{}
}
