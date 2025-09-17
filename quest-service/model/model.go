package model

import "common/entity"

type Quest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Difficulty  Difficulty `json:"difficulty"`
	ImageUrls   []string   `json:"imageUrls"`
	IsPrivate   bool       `json:"isPrivate"`
}

func MapQuestFromEntity(entity entity.Quest) Quest {
	return Quest{
		Title:       entity.Title,
		Description: entity.Description,
		Difficulty:  Difficulty{Level: entity.Difficulty.Level},
		ImageUrls:   entity.ImageUrls,
		IsPrivate:   entity.IsPrivate,
	}
}

type Difficulty struct {
	ID    uint   `json:"id"`
	Level string `json:"level"`
}
