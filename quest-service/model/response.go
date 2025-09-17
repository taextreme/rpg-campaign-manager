package model

type GetAllQuestResponse struct {
	Quests  []Quest `json:"quests"`
}

type GetAllDifficultyResponse struct {
	Difficulties  []Difficulty `json:"difficulties"`
}

type CreateQuestResponse struct {
	QuestID uint   `json:"questId"`
	Title       string     `json:"title"`
}

type DifficultyResponse struct {
	Level string `json:"level"`
}