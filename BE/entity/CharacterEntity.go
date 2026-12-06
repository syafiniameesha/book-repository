package entity

import (
	"time"

	"gorm.io/gorm"
)

type CharacterEntity struct {
	Id              string `json:"id" gorm:"primaryKey;column:id;type:varchar(36);comment:'participant unique id'"`
	Name            string `json:"name" gorm:"column:name;type:varchar(255);comment:'participant name'"`
	Description     string `json:"description" gorm:"column:description;type:text;comment:'participant description'"`
	BookId          string  `json:"book_id" gorm:"column:book_id;type:varchar(36);comment:'book id'"`
	CreatedAt       int64  `json:"created_at" gorm:"column:created_at;autoIncrement:false"`
	UpdatedAt       int64  `json:"updated_at" gorm:"column:updated_at;autoIncrement:false"`
}

func (CharacterEntity) TableName() string {
	return "character"
}

func (u *CharacterEntity) BeforeCreate(tx *gorm.DB) error {
	u.CreatedAt = time.Now().UnixMilli()
	return nil
}

func (u *CharacterEntity) BeforeUpdate(tx *gorm.DB) error {
	tx.Statement.SetColumn("updated_at", time.Now().UnixMilli())
	return nil
}
