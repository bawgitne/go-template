package routers

import (
	"github.com/bawgitne/TranslayExten/internal/controller"
	"github.com/bawgitne/TranslayExten/internal/middlewares"
	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	r := gin.Default()
	r.Use(middlewares.AuthenMiddleware())
	v1 := r.Group("/v1")
	{
		v1.GET("/ping/:hi", controller.NewPongController().Pong)
		v1.GET("/hello", controller.NewUserController().GetUserInfo)
	}
	return r
}
