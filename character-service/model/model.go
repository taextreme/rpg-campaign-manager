package model

import "common/entity"

type Character struct {
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Class       CharacterDetail `json:"class"`
	Race        CharacterDetail `json:"race"`
	ImageUrls   []string        `json:"imageUrls"`
	IsPrivate   bool            `json:"isPrivate"`
}

func MapCharacterFromEntity(entity entity.Character) Character {
	return Character{
		Title: entity.Title,
		Description: entity.Description,
		Class: CharacterDetail{Name: entity.Class.Name, Description: entity.Class.Description},
		Race: CharacterDetail{Name: entity.Race.Name, Description: entity.Race.Description},
		ImageUrls: entity.ImageUrls,
		IsPrivate: entity.IsPrivate,
	}
}

type CharacterDetail struct {
	ID			uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}
