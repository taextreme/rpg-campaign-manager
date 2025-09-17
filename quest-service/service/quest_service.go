package service

import (
	"common/entity"
	"net/http"
	"quest-service/model"
	"quest-service/repository"

	"github.com/labstack/echo/v4"
)

// Contain All Quest Service Functions and a quest repository
type QuestService struct {
	questRepository repository.QuestRepository
}

// Service Logic for Get Public Quest Data.
// Map quest entities data to a list of quest for response.
// Return Response or error from repository.
func (svc QuestService) GetAllPublicQuests() (*model.GetAllQuestResponse, *echo.HTTPError) {
	entities, err := svc.questRepository.FindAllPublicQuest()
	return mapQuestsToResponse(entities, err)
}

// Service Logic for Get All Quest Data.
// Map quest entities data to a list of quest for response.
// Return Response or error from repository.
func (svc QuestService) GetAllQuests() (*model.GetAllQuestResponse, *echo.HTTPError) {
	entities, err := svc.questRepository.FindAllQuest()
	return mapQuestsToResponse(entities, err)
}

// Helper Function to help handle error and map quests Data
func mapQuestsToResponse(entities *[]entity.Quest, err *echo.HTTPError) (*model.GetAllQuestResponse, *echo.HTTPError) {
	if err != nil {
		return nil, err
	}
	var result []model.Quest
	for _, entity := range *entities {
		result = append(result, model.MapQuestFromEntity(entity))
	}
	return &model.GetAllQuestResponse{Quests: result}, nil
}

// Service Logic for Get All Difficulty Data.
// Map difficulty entities data to a list of difficulty for response.
// Return Response or error from repository.
func (svc QuestService) GetAllDifficulties() (*model.GetAllDifficultyResponse, *echo.HTTPError) {
	entities, err := svc.questRepository.FindAllDifficulty()
	if err != nil {
		return nil, err
	}
	var result []model.Difficulty
	for _, entity := range *entities {
		result = append(result, model.Difficulty{ID: entity.ID, Level: entity.Level})
	}
	return &model.GetAllDifficultyResponse{Difficulties: result}, nil
}

// Service Logic for Create a new Quest.
// Map Create Quest Request data to a new entity.
// Send entity to repository for creating data.
// Return Response or error from repository.
func (svc QuestService) CreateQuest(request model.CreateQuestRequest) (*model.CreateQuestResponse, *echo.HTTPError) {
	var entity entity.Quest = entity.Quest{
		UserID:      request.UserID,
		Title:       request.Title,
		Description: request.Description,
		LevelID:     request.LevelID,
		ImageUrls:   request.ImageUrls,
		IsPrivate:   request.IsPrivate,
	}
	result, err := svc.questRepository.CreateQuest(entity)
	if err != nil {
		return nil, err
	}
	return &model.CreateQuestResponse{QuestID: result.ID, Title: result.Title}, nil
}

// Service Logic for getting questdata by ID.
// Send Quest ID to get data from repository.
// Map entity data to character response data.
// Return Response or error from repository.
func (svc QuestService) GetQuestById(id uint) (*model.Quest, *echo.HTTPError) {
	entity, err := svc.questRepository.FindQuestById(id)
	if err != nil {
		return nil, err
	}
	result := model.MapQuestFromEntity(*entity)
	return &result, nil
}

// Service Logic for updating quest data.
// Send Quest ID to get data from repository.
// Compare User ID from token if not equal send error.
// Compare and Map Quest Update request data to entity data.
// Send Update Quest Entity to repository for updating.
// Map entity data to character response data.
// Return Response or error from repository.
func (svc QuestService) UpdateQuest(userId uint, request model.UpdateQuestRequest) (*model.Quest, *echo.HTTPError) {
	entity, err := svc.questRepository.FindQuestById(request.QuestID)
	if err != nil {
		return nil, err
	}
	if userId != entity.UserID {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "Cannot Update Other User Quest")
	}
	model.MapUpdateQuestRequestToEntity(request, entity)
	entity, err = svc.questRepository.UpdateQuest(*entity)
	if err != nil {
		return nil, err
	}
	result := model.MapQuestFromEntity(*entity)
	return &result, nil
}

// Service Logic for deleteing quest data.
// Send Quest ID to get data from repository.
// Compare User ID from token if not equal send error.
// Send Quest ID to repository for delete.
// Return Response or error from repository.
func (svc QuestService) DeleteQuestById(userId uint, questId uint) *echo.HTTPError {
	entity, err := svc.questRepository.FindQuestById(questId)
	if err != nil {
		return err
	}
	if userId != entity.UserID {
		return echo.NewHTTPError(http.StatusUnauthorized, "Cannot Delete Other User Quest")
	}
	return svc.questRepository.DeleteQuestById(questId)
}

// Service Logic for Create a new Difficulty.
// Map Create Difficulty Request data to a new entity.
// Set isActive to true.
// Send difficulty entity to repository for creating data.
// Map new entity data to response
// Return Response or error from repository.
func (svc QuestService) CreateDifficulty(request model.CreateDifficultyRequest) (*model.DifficultyResponse, *echo.HTTPError) {
	var entity entity.Difficulty = entity.Difficulty{
		Level:    request.Level,
		IsActive: true,
	}
	result, err := svc.questRepository.CreateDifficulty(entity)
	if err != nil {
		return nil, err
	}
	return &model.DifficultyResponse{Level: result.Level}, nil
}

// Service Logic for updating difficulty data.
// Send Difficulty ID to get data from repository.
// Compare and Map Difficulty Update request data to entity data.
// Send Update Difficulty Entity to repository for updating.
// Map new entity data to response data.
// Return Response or error from repository.
func (svc QuestService) UpdateDifficulty(request model.UpdateDifficultyRequest) (*model.Difficulty, *echo.HTTPError) {
	entity, err := svc.questRepository.FindDifficultyById(request.LevelID)
	if err != nil {
		return nil, err
	}
	if len(request.Level) > 0 && entity.Level != request.Level {
		entity.Level = request.Level
	}
	entity, err = svc.questRepository.UpdateDifficulty(*entity)
	if err != nil {
		return nil, err
	}
	return &model.Difficulty{ID: entity.ID, Level: entity.Level}, nil
}

// Service Logic for delete difficulty data.
// Send Difficulty ID to repository for deleting.
// Return Response or error from repository.
func (svc QuestService) DeleteDifficultyById(difficultyId uint) *echo.HTTPError {
	return svc.questRepository.DeleteDifficultyById(difficultyId)
}

func NewQuestService(questRepository repository.QuestRepository) QuestService {
	return QuestService{questRepository}
}
