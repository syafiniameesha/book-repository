package dto

import "bookrepository/entity"

// BookDto represents the public data of a book to be returned by APIs.
type BookDto struct {
	Id                string            `json:"id"`
	Name              string            `json:"name"`
	Description       string            `json:"description"`
}

// GetBookDto converts a BookEntity into a BookDto, hiding sensitive fields.
func GetBookDto(book entity.BookEntity) BookDto {
	return BookDto{
		Id:          book.Id,
		Name:        book.Name,
		Description: book.Description,
	}
}
