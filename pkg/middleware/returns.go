package middleware

import (
	"github.com/gin-gonic/gin"
)

// Returns 兜底返回
func Returns(c *gin.Context) {
	// todo
	c.Next()
}
