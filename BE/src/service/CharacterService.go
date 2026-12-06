package service

import (
	"bookrepository/config/mysql"
	"bookrepository/entity"
	"bookrepository/src/dto"
)

type CharacterServiceImpl struct {
}

func (c *CharacterServiceImpl) GetCharacterByIdHelper(id string) dto.ResponseDto {
	var character entity.CharacterEntity
	_db := mysql.GetDB()

	if err := _db.Where("id = ?", id).First(&character).Error; err != nil {
		return dto.Fail("Character not found")
	}


	characterdto := dto.GetCharacterDto(character)
	return dto.Success(characterdto)
}

func (c *CharacterServiceImpl) GetCharacterList(bookId string) dto.ResponseDto {
	var characters []entity.CharacterEntity
	_db := mysql.GetDB()

	if err := _db.Where("book_id = ?", bookId).Find(&characters).Error; err != nil {
		return dto.Fail("Characters not found")
	}

	var characterdtos []dto.CharacterDto
	for _, character := range characters {
		characterdtos = append(characterdtos, dto.GetCharacterDto(character))
	}

	return dto.Success(characterdtos)
}

func (c *CharacterServiceImpl) CreateCharacter(name string, description string, bookId string) dto.ResponseDto {
	var character entity.CharacterEntity
	_db := mysql.GetDB()

	character = entity.CharacterEntity{
		Name:        name,
		Description: description,
		BookId:      bookId,
	}

	if err := _db.Create(&character).Error; err != nil {
		return dto.Fail("Failed to create character")
	}

	characterdto := dto.GetCharacterDto(character)
	return dto.Success(characterdto)
}

func (c *CharacterServiceImpl) EditCharacter(id string, name string, description string, bookId string) dto.ResponseDto {
	var character entity.CharacterEntity
	_db := mysql.GetDB()

	if err := _db.Where("id = ?", id).First(&character).Error; err != nil {
		return dto.Fail("Character not found")
	}

	character.Name = name
	character.Description = description
	character.BookId = bookId

	if err := _db.Save(&character).Error; err != nil {
		return dto.Fail("Failed to edit character")
	}

	characterdto := dto.GetCharacterDto(character)
	return dto.Success(characterdto)
}

func (c *CharacterServiceImpl) DeleteCharacter(id string) dto.ResponseDto {
	var character entity.CharacterEntity
	_db := mysql.GetDB()
	if err := _db.Where("id = ?", id).First(&character).Error; err != nil {
		return dto.Fail("Character not found")
	}

	if err := _db.Delete(&character).Error; err != nil {
		return dto.Fail("Failed to delete character")
	}

	return dto.Success(nil)
}