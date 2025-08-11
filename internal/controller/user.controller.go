package controller

import (

	"github.com/bawgitne/TranslayExten/internal/service"
	"github.com/bawgitne/TranslayExten/pkg/response"
	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService *service.UserService
}

func NewUserController() *UserController {
	return &UserController{
		userService: service.NewUserService(),
	}
}

func (uc *UserController) GetUserInfo(c *gin.Context) {
	response.SuccessResponse(c , 20000, []string{"hihi"})
}
