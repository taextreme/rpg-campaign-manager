package model

import (
	"common/entity"

	"github.com/lib/pq"
)

type CreateCharacterRequest struct {
	UserID      uint     `json:"userId" validate:"required"`
	Title       string   `json:"title" validate:"required"`
	Description string   `json:"description"`
	ClassID     uint     `json:"classId" validate:"required"`
	RaceID      uint     `json:"raceId" validate:"required"`
	ImageUrls   []string `json:"imageUrls"`
	IsPrivate   bool     `json:"isPrivate"`
}

type UpdateCharacterRequest struct {
	CharacterID uint     `json:"characterId" validate:"required"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	ClassID     uint     `json:"class_id"`
	RaceID      uint     `json:"race_id"`
	ImageUrls   []string `json:"image_urls"`
	IsPrivate   bool     `json:"is_private"`
}

func MapUpdateCharacterRequestToEntity(request UpdateCharacterRequest, character *entity.Character) {
	if len(request.Title) > 0 {
		character.Title = request.Title
	}
	if len(request.Description) > 0 {
		character.Description = request.Description
	}
	if request.ClassID > 0 && character.ClassID != request.ClassID {
		character.ClassID = request.ClassID
	}
	if request.RaceID > 0 && character.RaceID != request.RaceID {
		character.RaceID = request.RaceID
	}
	if len(request.ImageUrls) > 0 {
		character.ImageUrls = pq.StringArray(request.ImageUrls)
	}
	if request.IsPrivate != character.IsPrivate {
		character.IsPrivate = request.IsPrivate
	}
}

type CreateCharacterDetailRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description" validate:"required"`
}

type UpdateCharacterDetailRequest struct {
	ID          uint   `json:"id" validate:"required"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func MapUpdateCharacterDetailRequestToClassEntity(request UpdateCharacterDetailRequest, class *entity.CharacterClass) {
	if len(request.Name) > 0 {
		class.Name = request.Name
	}
	if len(request.Description) > 0 {
		class.Description = request.Description
	}
}

func MapUpdateCharacterDetailRequestToRaceEntity(request UpdateCharacterDetailRequest, race *entity.CharacterRace) {
	if len(request.Name) > 0 {
		race.Name = request.Name
	}
	if len(request.Description) > 0 {
		race.Description = request.Description
	}
}