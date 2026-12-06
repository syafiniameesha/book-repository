package dto

import "bookrepository/entity"

// CharacterDto represents the public data of a character to be returned by APIs.
type CharacterDto struct {
	Id                string            `json:"id"`
	Name              string            `json:"name"`
	Description       string            `json:"description"`
	BookId            string            `json:"book_id"`
}

// GetCharacterDto converts a CharacterEntity into a CharacterDto, hiding sensitive fields.
func GetCharacterDto(character entity.CharacterEntity) CharacterDto {
	return CharacterDto{
		Id:          character.Id,
		Name:        character.Name,
		Description: character.Description,
		BookId:      character.BookId,
	}
}
