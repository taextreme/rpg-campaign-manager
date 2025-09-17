package entity

import (
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type Quest struct {
	gorm.Model
	UserID      uint
	Title       string `gorm:"unique"`
	Description string `gorm:"size:5000"`
	LevelID     uint
	Difficulty  Difficulty     `gorm:"foreignKey:LevelID;constraint:OnDelete:SET NULL"` //Belong to Relationship with Difficulty Data using Level ID
	ImageUrls   pq.StringArray `gorm:"size:10;type:text[]"`
	IsPrivate   bool
}

func (Quest) TableName() string {
	return "quest"
}

type Difficulty struct {
	gorm.Model
	Level    string `gorm:"unique"`
	IsActive bool
}

func (Difficulty) TableName() string {
	return "difficulty"
}
