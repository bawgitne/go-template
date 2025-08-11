package initialize

import (
	"github.com/bawgitne/TranslayExten/internal/controller"
	"github.com/bawgitne/TranslayExten/internal/middlewares"
	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {
	r := gin.Default()
	r.Use(middlewares.AuthenMiddleware())
	v1 := r.Group("/v1")
	{
		v1.GET("/ping/:hi", controller.NewPongController().Pong)
		v1.GET("/hello", controller.NewUserController().GetUserInfo)
	}
	return r
}
