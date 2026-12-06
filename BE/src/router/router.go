package router

import (
	"bookrepository/src/controllers"

	"github.com/gin-gonic/gin"
)

func InitRouter(r *gin.Engine) {
	route := r.Group("/bookrepository/be")
	route.POST("/book/detail", controllers.BookCtrl.GetBookById)
	route.POST("/character/detail", controllers.CharacterCtrl.GetCharacterById)
}
