package def

import "github.com/gin-gonic/gin"

type Router struct {
	Method       string
	RelativePath string
	NotPerm      bool
	NotJWT       bool
	Permission   string
	Handlers     []gin.HandlerFunc
}
