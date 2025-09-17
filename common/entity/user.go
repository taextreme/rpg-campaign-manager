package entity

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	UserName   string `gorm:"unique"`
	Password   string
	IsAdmin    bool
	Characters []Character `gorm:"foreignKey:UserID"` // Has Many Relationship with Character
	Quests     []Quest     `gorm:"foreignKey:UserID"` // Has Many Relationship with Character
}

func (User) TableName() string {
	return "user"
}
