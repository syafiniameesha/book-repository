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

func (c *CharacterController) GetCharacterList(context *gin.Context) {
	bookId := context.PostForm("bookId")
	r := service.ICharacterService.GetCharacterList(bookId)
	context.JSON(http.StatusOK, r)
}

func (c *CharacterController) CreateCharacter(context *gin.Context) {
	name := context.PostForm("name")
	description := context.PostForm("description")
	bookId := context.PostForm("bookId")

	r := service.ICharacterService.CreateCharacter(name, description, bookId)
	context.JSON(http.StatusOK, r)
}

func (c *CharacterController) EditCharacter(context *gin.Context) {
	id := context.PostForm("id")
	name := context.PostForm("name")
	description := context.PostForm("description")
	bookId := context.PostForm("bookId")

	r := service.ICharacterService.EditCharacter(id, name, description, bookId)
	context.JSON(http.StatusOK, r)
}

func (c *CharacterController) DeleteCharacter(context *gin.Context) {
	id := context.PostForm("id")
	r := service.ICharacterService.DeleteCharacter(id)
	context.JSON(http.StatusOK, r)
}
