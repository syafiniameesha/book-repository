package router

import (
	"bookrepository/src/controllers"

	"github.com/gin-gonic/gin"
)

func InitRouter(r *gin.Engine) {
	route := r.Group("/bookrepository/be")
	route.POST("/book/detail", controllers.BookCtrl.GetBookById)
	route.POST("/book/list", controllers.BookCtrl.GetBookList)
	route.POST("/book/create", controllers.BookCtrl.CreateBook)
	route.POST("/book/edit", controllers.BookCtrl.EditBook)
	route.POST("/book/delete", controllers.BookCtrl.DeleteBook)
	
	route.POST("/character/detail", controllers.CharacterCtrl.GetCharacterById)
	route.POST("/character/list", controllers.CharacterCtrl.GetCharacterList)
	route.POST("/character/create", controllers.CharacterCtrl.CreateCharacter)
	route.POST("/character/edit", controllers.CharacterCtrl.EditCharacter)
	route.POST("/character/delete", controllers.CharacterCtrl.DeleteCharacter)
}
