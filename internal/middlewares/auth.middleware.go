package middlewares

import (
	"github.com/bawgitne/TranslayExten/pkg/response"
	"github.com/gin-gonic/gin"
)

func AuthenMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token != "valid-token" {
			response.ErrorResponse(c, 30003)
			c.Abort()
			return
		}
		c.Next()
	}
}
