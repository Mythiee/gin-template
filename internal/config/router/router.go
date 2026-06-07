package router

import (
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go-gin/internal/api"
	"go-gin/internal/config/logger"
)

func InitRouter() {
	router := gin.New()
	router.Use(logger.GinLogger(), logger.GinRecovery(true))
	router.GET("/", func(c *gin.Context) {
		c.String(200, "Welcome!!!")
	})
	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "hello world")
	})

	apiRouter := router.Group("/api")
	apiRouter.Use(AuthMiddleware())
	apiRouter.GET("/user/:id", api.NewUserApi().QueryUserById)
	apiRouter.POST("/mq/publish", api.NewMQApi().Publish)

	err := router.Run(viper.GetString("app.port"))
	if err != nil {
		panic(err)
	}
}
