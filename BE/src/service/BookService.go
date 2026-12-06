package service

import (
	"bookrepository/config/mysql"
	"bookrepository/entity"
	"bookrepository/src/dto"
)

type BookServiceImpl struct {
}

func (p *BookServiceImpl) GetBookByIdHelper(id string) dto.ResponseDto {
	var book entity.BookEntity
	_db := mysql.GetDB()

	if err := _db.Where("id = ?", id).First(&book).Error; err != nil {
		return dto.Fail("Book not found")
	}


	bookdto := dto.GetBookDto(book)
	return dto.Success(bookdto)
}


