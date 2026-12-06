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


