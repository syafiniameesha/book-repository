package entity

import (
	"time"

	"gorm.io/gorm"
)

type BookEntity struct {
	Id              string `json:"id" gorm:"primaryKey;column:id;type:varchar(36);comment:'participant unique id'"`
	Name            string `json:"name" gorm:"column:name;type:varchar(255);comment:'participant name'"`
	Description     string `json:"description" gorm:"column:description;type:text;comment:'participant description'"`
	CreatedAt       int64  `json:"created_at" gorm:"column:created_at;autoIncrement:false"`
	UpdatedAt       int64  `json:"updated_at" gorm:"column:updated_at;autoIncrement:false"`
}

func (BookEntity) TableName() string {
	return "book"
}

func (u *BookEntity) BeforeCreate(tx *gorm.DB) error {
	u.CreatedAt = time.Now().UnixMilli()
	return nil
}

func (u *BookEntity) BeforeUpdate(tx *gorm.DB) error {
	tx.Statement.SetColumn("updated_at", time.Now().UnixMilli())
	return nil
}
