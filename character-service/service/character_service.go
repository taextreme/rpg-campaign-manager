package service

import (
	"character-service/model"
	"character-service/repository"
	"common/entity"
	"net/http"

	"github.com/labstack/echo/v4"
)

// Contain All Character Service Functions and a character repository
type CharacterService struct {
	characterRepository repository.CharacterRepository
}

// Service Logic for Get Public Characters Data.
// Map character entities data to a list of character for response.
// Return Response or error from repository.
func (svc CharacterService) GetAllPublicCharacters() (*model.GetAllCharacterResponse, *echo.HTTPError) {
	entities, err := svc.characterRepository.FindAllPublicCharacter()
	return mapCharactersToResponse(entities, err)
}

// Service Logic for Get All Character Data.
// Map character entities data to a list of character for response.
// Return Response or error from repository.
func (svc CharacterService) GetAllCharacters() (*model.GetAllCharacterResponse, *echo.HTTPError) {
	entities, err := svc.characterRepository.FindAllCharacter()
	return mapCharactersToResponse(entities, err)
}

// Helper Function to help handle error and map Characters Data
func mapCharactersToResponse(entities *[]entity.Character, err *echo.HTTPError) (*model.GetAllCharacterResponse, *echo.HTTPError) {
	if err != nil {
		return nil, err
	}
	var result []model.Character
	for _, entity := range *entities {
		result = append(result, model.MapCharacterFromEntity(entity))
	}
	return &model.GetAllCharacterResponse{Characters: result}, nil
}

// Service Logic for Get All Class Data.
// Map class entities data to a list of class for response.
// Return Response or error from repository.
func (svc CharacterService) GetAllClasses() (*model.GetAllCharacterDetailResponse, *echo.HTTPError) {
	entities, err := svc.characterRepository.FindAllClass()
	if err != nil {
		return nil, err
	}
	var result []model.CharacterDetail
	for _, entity := range *entities {
		result = append(result, model.CharacterDetail{ID: entity.ID, Name: entity.Name, Description: entity.Description})
	}
	return &model.GetAllCharacterDetailResponse{Classes: result}, nil
}

// Service Logic for Get All Race Data.
// Map race entities data to a list of race for response.
// Return Response or error from repository.
func (svc CharacterService) GetAllRaces() (*model.GetAllCharacterDetailResponse, *echo.HTTPError) {
	entities, err := svc.characterRepository.FindAllRace()
	if err != nil {
		return nil, err
	}
	var result []model.CharacterDetail
	for _, entity := range *entities {
		result = append(result, model.CharacterDetail{ID: entity.ID, Name: entity.Name, Description: entity.Description})
	}
	return &model.GetAllCharacterDetailResponse{Classes: result}, nil
}

// Service Logic for Create a new Character.
// Map Create Character Request data to a new entity.
// Send entity to repository for creating data.
// Return Response or error from repository.
func (svc CharacterService) CreateCharacter(request model.CreateCharacterRequest) (*model.CreateCharacterResponse, *echo.HTTPError) {
	var entity entity.Character = entity.Character{
		UserID:      request.UserID,
		Title:       request.Title,
		Description: request.Description,
		ClassID:     request.ClassID,
		RaceID:      request.RaceID,
		ImageUrls:   request.ImageUrls,
		IsPrivate:   request.IsPrivate,
	}
	result, err := svc.characterRepository.CreateCharacter(entity)
	if err != nil {
		return nil, err
	}
	return &model.CreateCharacterResponse{CharacterID: result.ID, Title: result.Title}, nil
}

// Service Logic for getting character data by ID.
// Send Character ID to get data from repository.
// Map entity data to character response data.
// Return Response or error from repository.
func (svc CharacterService) GetCharacterById(id uint) (*model.Character, *echo.HTTPError) {
	entity, err := svc.characterRepository.FindCharacterById(id)
	if err != nil {
		return nil, err
	}
	result := model.MapCharacterFromEntity(*entity)
	return &result, nil
}

// Service Logic for updating character data.
// Send Character ID to get data from repository.
// Compare User ID from token if not equal send error.
// Compare and Map Character Update request data to entity data.
// Send Update Character Entity to repository for updating.
// Map entity data to character response data.
// Return Response or error from repository.
func (svc CharacterService) UpdateCharacter(userId uint, request model.UpdateCharacterRequest) (*model.Character, *echo.HTTPError) {
	entity, err := svc.characterRepository.FindCharacterById(request.CharacterID)
	if err != nil {
		return nil, err
	}
	if userId != entity.UserID {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "Cannot Update Other User Character")
	}
	model.MapUpdateCharacterRequestToEntity(request, entity)
	entity, err = svc.characterRepository.UpdateCharacter(*entity)
	if err != nil {
		return nil, err
	}
	result := model.MapCharacterFromEntity(*entity)
	return &result, nil
}

// Service Logic for deleteing character data.
// Send Character ID to get data from repository.
// Compare User ID from token if not equal send error.
// Send Character ID to repository for delete.
// Return Response or error from repository.
func (svc CharacterService) DeleteCharacterById(userId uint, characterId uint) *echo.HTTPError {
	entity, err := svc.characterRepository.FindCharacterById(characterId)
	if err != nil {
		return err
	}
	if userId != entity.UserID {
		return echo.NewHTTPError(http.StatusUnauthorized, "Cannot Delete Other User Character")
	}
	return svc.characterRepository.DeleteCharacterById(characterId)
}

// Service Logic for Create a new Class.
// Map Create Class Request data to a new entity.
// Set isActive to true.
// Send class entity to repository for creating data.
// Map new entity data to response
// Return Response or error from repository.
func (svc CharacterService) CreateCharacterClass(request model.CreateCharacterDetailRequest) (*model.CreateCharacterClassResponse, *echo.HTTPError) {
	var entity entity.CharacterClass = entity.CharacterClass{
		Name:        request.Name,
		Description: request.Description,
		IsActive:    true,
	}
	result, err := svc.characterRepository.CreateCharacterClass(entity)
	if err != nil {
		return nil, err
	}
	return &model.CreateCharacterClassResponse{ClassID: result.ID, Name: result.Name}, nil
}

// Service Logic for Create a new Race.
// Map Create Race Request data to a new entity.
// Set isActive to true.
// Send entity to repository for creating data.
// Map new entity data to response
// Return Response or error from repository.
func (svc CharacterService) CreateCharacterRace(request model.CreateCharacterDetailRequest) (*model.CreateCharacterRaceResponse, *echo.HTTPError) {
	var entity entity.CharacterRace = entity.CharacterRace{
		Name:        request.Name,
		Description: request.Description,
		IsActive:    true,
	}
	result, err := svc.characterRepository.CreateCharacterRace(entity)
	if err != nil {
		return nil, err
	}
	return &model.CreateCharacterRaceResponse{ClassID: result.ID, Name: result.Name}, nil
}

// Service Logic for updating class data.
// Send Class ID to get data from repository.
// Compare and Map Class Update request data to entity data.
// Send Update Class Entity to repository for updating.
// Map new entity data to response data.
// Return Response or error from repository.
func (svc CharacterService) UpdateCharacterClass(request model.UpdateCharacterDetailRequest) (*model.CharacterDetail, *echo.HTTPError) {
	entity, err := svc.characterRepository.FindClassById(request.ID)
	if err != nil {
		return nil, err
	}
	model.MapUpdateCharacterDetailRequestToClassEntity(request, entity)
	entity, err = svc.characterRepository.UpdateCharacterClass(*entity)
	if err != nil {
		return nil, err
	}
	return &model.CharacterDetail{ID: entity.ID, Name: entity.Name, Description: entity.Description}, nil
}

// Service Logic for updating race data.
// Send Race ID to get data from repository.
// Compare and Map Race Update request data to entity data.
// Send Update Race Entity to repository for updating.
// Map new entity data to response data.
// Return Response or error from repository.
func (svc CharacterService) UpdateCharacterRace(request model.UpdateCharacterDetailRequest) (*model.CharacterDetail, *echo.HTTPError) {
	entity, err := svc.characterRepository.FindRaceById(request.ID)
	if err != nil {
		return nil, err
	}
	model.MapUpdateCharacterDetailRequestToRaceEntity(request, entity)
	entity, err = svc.characterRepository.UpdateCharacterRace(*entity)
	if err != nil {
		return nil, err
	}
	return &model.CharacterDetail{ID: entity.ID, Name: entity.Name, Description: entity.Description}, nil
}

// Service Logic for delete class data.
// Send Class ID to repository for deleting.
// Return Response or error from repository.
func (svc CharacterService) DeleteCharacterClassById(classId uint) *echo.HTTPError {
	return svc.characterRepository.DeleteCharacterClassById(classId)
}


// Service Logic for delete race data.
// Send Race ID to repository for deleting.
// Return Response or error from repository.
func (svc CharacterService) DeleteCharacterRaceById(classId uint) *echo.HTTPError {
	return svc.characterRepository.DeleteCharacterRaceById(classId)
}

func NewCharacterService(userRepository repository.CharacterRepository) CharacterService {
	return CharacterService{userRepository}
}
