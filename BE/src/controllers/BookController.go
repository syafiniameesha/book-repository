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

func (p *BookController) GetBookList(context *gin.Context) {
	r := service.IBookService.GetBookList()
	context.JSON(http.StatusOK, r)
}

func (p *BookController) CreateBook(context *gin.Context) {
	name := context.PostForm("name")
	description := context.PostForm("description")

	r := service.IBookService.CreateBook(name, description)
	context.JSON(http.StatusOK, r)
}

func (p *BookController) EditBook(context *gin.Context) {
	id := context.PostForm("id")
	name := context.PostForm("name")
	description := context.PostForm("description")

	r := service.IBookService.EditBook(id, name, description)
	context.JSON(http.StatusOK, r)
}

func (p *BookController) DeleteBook(context *gin.Context) {
	id := context.PostForm("id")
	r := service.IBookService.DeleteBook(id)
	context.JSON(http.StatusOK, r)
}