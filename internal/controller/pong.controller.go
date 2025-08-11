package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type PongController struct{}

func NewPongController() *PongController{
	return &PongController{}
}

func (pc *PongController) Pong(c *gin.Context) {
	hi := c.Param("hi")
	c.JSON(http.StatusOK, gin.H{
		"message": `pong` + hi,
	})
}
