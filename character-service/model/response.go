package model

type GetAllCharacterResponse struct {
	Characters []Character `json:"characters"`
}

type GetAllCharacterDetailResponse struct {
	Classes []CharacterDetail `json:"classes"`
}

type CreateCharacterResponse struct {
	CharacterID uint   `json:"characterId"`
	Title       string `json:"title"`
}

type CreateCharacterClassResponse struct {
	ClassID uint   `json:"characterId"`
	Name        string `json:"name"`
}

type CreateCharacterRaceResponse struct {
	ClassID uint   `json:"characterId"`
	Name        string `json:"name"`
}
