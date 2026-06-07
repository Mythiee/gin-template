package router

import "github.com/gin-gonic/gin"

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Token")

		if token != "123" {
			c.JSON(401, gin.H{"code": 401, "msg": "<UNK>"})
			c.Abort()
			return
		}

		c.Next()
	}
}
