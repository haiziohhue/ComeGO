package anno

import (
	"github.com/google/wire"
)

// Component 描述核心功能
type Component interface {
	Provider() wire.ProviderSet
}
type EndPoint interface {
}
type Anno interface {
}
