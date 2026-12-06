package controllers

import (
	"bookrepository/src/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type BookController struct{}


func (p *BookController) GetBookById(context *gin.Context) {
	id := context.PostForm("id")
	r := service.IBookService.GetBookByIdHelper(id)
	context.JSON(http.StatusOK, r)
}
