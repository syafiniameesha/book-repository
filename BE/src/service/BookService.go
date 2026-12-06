package service

import (
	"bookrepository/config/mysql"
	"bookrepository/entity"
	"bookrepository/src/dto"
	"bookrepository/src/tools"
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

func (p *BookServiceImpl) GetBookList() dto.ResponseDto {
	var books []entity.BookEntity
	_db := mysql.GetDB()

	if err := _db.Where("created_at != ?", 0).Find(&books).Error; err != nil {
		return dto.Fail("Books not found")
	}

	var bookdtos []dto.BookDto
	for _, book := range books {
		bookdtos = append(bookdtos, dto.GetBookDto(book))
	}

	return dto.Success(bookdtos)
}

func (p *BookServiceImpl) CreateBook(name string, description string) dto.ResponseDto {
	_db := mysql.GetDB()

	book := entity.BookEntity{
		Id: 	tools.NewUuid(),
		Name:        name,
		Description: description,
	}

	if err := _db.Create(&book).Error; err != nil {
		return dto.Fail("Failed to create book")
	}

	bookdto := dto.GetBookDto(book)
	return dto.Success(bookdto)
}

func (p *BookServiceImpl) EditBook(id string, name string, description string) dto.ResponseDto {
	_db := mysql.GetDB()

	var book entity.BookEntity
	if err := _db.Where("id = ?", id).First(&book).Error; err != nil {
		return dto.Fail("Book not found")
	}

	book.Name = name
	book.Description = description

	if err := _db.Save(&book).Error; err != nil {
		return dto.Fail("Failed to edit book")
	}

	bookdto := dto.GetBookDto(book)
	return dto.Success(bookdto)
}

func (p *BookServiceImpl) DeleteBook(id string) dto.ResponseDto {
	_db := mysql.GetDB()

	var book entity.BookEntity
	if err := _db.Where("id = ?", id).First(&book).Error; err != nil {
		return dto.Fail("Book not found")
	}

	if err := _db.Delete(&book).Error; err != nil {
		return dto.Fail("Failed to delete book")
	}

	return dto.Success("Book deleted successfully")
}