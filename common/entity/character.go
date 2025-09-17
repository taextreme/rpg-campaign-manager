package entity

import (
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type Character struct {
	gorm.Model
	UserID      uint
	Title       string `gorm:"unique"`
	Description string `gorm:"size:5000"`
	ClassID     uint
	Class       CharacterClass `gorm:"foreignKey:ClassID;constraint:OnDelete:SET NULL"` //Belong to Relationship with Class Data using Class ID
	RaceID      uint
	Race        CharacterRace  `gorm:"foreignKey:RaceID;constraint:OnDelete:SET NULL"` //Belong to Relationship with Race Data using Race ID
	ImageUrls   pq.StringArray `gorm:"size:10;type:text[];"`
	IsPrivate   bool
}

func (Character) TableName() string {
	return "character"
}

type CharacterClass struct {
	gorm.Model
	Name        string `gorm:"unique"`
	Description string `gorm:"size:5000"`
	IsActive	bool
}

func (CharacterClass) TableName() string {
	return "character_class"
}

type CharacterRace struct {
	gorm.Model
	Name        string `gorm:"unique"`
	Description string `gorm:"size:5000"`
	IsActive	bool
}

func (CharacterRace) TableName() string {
	return "character_race"
}
