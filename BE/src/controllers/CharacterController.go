package controllers

import (
	"bookrepository/src/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CharacterController struct{}


func (c *CharacterController) GetCharacterById(context *gin.Context) {
	id := context.PostForm("id")
	r := service.ICharacterService.GetCharacterByIdHelper(id)
	context.JSON(http.StatusOK, r)
}
