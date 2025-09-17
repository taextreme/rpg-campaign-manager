package model

import (
	"common/entity"

	"github.com/lib/pq"
)

type CreateQuestRequest struct {
	UserID      uint     `json:"userId" validate:"required"`
	Title       string   `json:"title" validate:"required"`
	Description string   `json:"description"`
	LevelID     uint     `json:"levelId" validate:"required"`
	ImageUrls   []string `json:"imageUrls"`
	IsPrivate   bool     `json:"isPrivate"`
}

type UpdateQuestRequest struct {
	QuestID     uint     `json:"questId" validate:"required"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	LevelID     uint     `json:"levelId"`
	ImageUrls   []string `json:"imageUrls"`
	IsPrivate   bool     `json:"isPrivate"`
}

func MapUpdateQuestRequestToEntity(request UpdateQuestRequest, quest *entity.Quest) {
	if len(request.Title) > 0 {
		quest.Title = request.Title
	}
	if len(request.Description) > 0 {
		quest.Description = request.Description
	}
	if request.LevelID > 0 && quest.LevelID != request.LevelID {
		quest.LevelID = request.LevelID
	}
	if len(request.ImageUrls) > 0 {
		quest.ImageUrls = pq.StringArray(request.ImageUrls)
	}
	if request.IsPrivate != quest.IsPrivate {
		quest.IsPrivate = request.IsPrivate
	}
}

type CreateDifficultyRequest struct {
	Level string `json:"level" validate:"required"`
}

type UpdateDifficultyRequest struct {
	LevelID uint   `json:"levelId" validate:"required"`
	Level   string `json:"level"`
}
