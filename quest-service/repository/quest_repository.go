package repository

import (
	"common/entity"
	"net/http"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

// For Communicating with a database.
// Access Quest and Difficulty Table
type QuestRepository struct {
	db *gorm.DB
}

// Function for finding all public quest data.
// Query All quest data where isPrivate is false.
// Return list of quest data or an error.
func (repo QuestRepository) FindAllPublicQuest() (*[]entity.Quest, *echo.HTTPError) {
	var quests []entity.Quest
	dbResponse := repo.db.Where(entity.Quest{IsPrivate: false}).Find(&quests)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &quests, nil
}

// Function for finding all quest data.
// Query All quest data.
// Return list of quest data or an error.
func (repo QuestRepository) FindAllQuest() (*[]entity.Quest, *echo.HTTPError) {
	var quests []entity.Quest
	dbResponse := repo.db.Find(&quests)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &quests, nil
}

// Function for finding all difficulty data.
// Query All difficulty data.
// Return list of difficulty data or an error.
func (repo QuestRepository) FindAllDifficulty() (*[]entity.Difficulty, *echo.HTTPError) {
	var difficulties []entity.Difficulty
	dbResponse := repo.db.Find(&difficulties)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &difficulties, nil
}

// Function for finding a difficulty data by id.
// Query a difficulty data where id is input id.
// Return difficulty data or an error.
func (repo QuestRepository) FindDifficultyById(id uint) (*entity.Difficulty, *echo.HTTPError) {
	var entity entity.Difficulty
	dbResponse := repo.db.Where("id = ?", id).Find(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for create a new quest data.
// Insert new quest data into the database.
// Return quest data with ID or an error.
func (repo QuestRepository) CreateQuest(entity entity.Quest) (*entity.Quest, *echo.HTTPError) {
	dbResponse := repo.db.Create(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for finding a quest data by id.
// Query a difficulty data where id is input id and join with difficulty data.
// Return difficulty data or an error.
func (repo QuestRepository) FindQuestById(id uint) (*entity.Quest, *echo.HTTPError) {
	var entity entity.Quest
	dbResponse := repo.db.Preload("Difficulty").Where("id = ?", id).Find(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for updating a quest data.
// Upsert a new quest data into the database.
// Return quest data or an error.
func (repo QuestRepository) UpdateQuest(entity entity.Quest) (*entity.Quest, *echo.HTTPError) {
	dbResponse := repo.db.Save(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for deleting a quest data.
// Hard Delete a quest data from the database using Id.
// Return nil or an error.
func (repo QuestRepository) DeleteQuestById(id uint) *echo.HTTPError {
	dbResponse := repo.db.Unscoped().Delete(&entity.Quest{Model: gorm.Model{ID: id}})
	if dbResponse.Error != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return nil
}

// Function for create a new difficulty data.
// Insert new difficulty data into the database.
// Return difficulty data with ID or an error.
func (repo QuestRepository) CreateDifficulty(entity entity.Difficulty) (*entity.Difficulty, *echo.HTTPError) {
	dbResponse := repo.db.Create(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for updating a difficulty data.
// Upsert a new difficulty data into the database.
// Return difficulty data or an error.
func (repo QuestRepository) UpdateDifficulty(entity entity.Difficulty) (*entity.Difficulty, *echo.HTTPError) {
	dbResponse := repo.db.Save(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for soft delete a difficulty  data.
// Query a difficulty  data using id.
// Update isActive boolean to false.
// Soft Delete a difficulty data.
// Return nil or an error.
func (repo QuestRepository) DeleteDifficultyById(id uint) *echo.HTTPError {
	dbResponse := repo.db.Model(&entity.Difficulty{}).Where("id = ?", id).Update("is_active", false)
	if dbResponse.Error != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	dbResponse = repo.db.Delete(&entity.Difficulty{Model: gorm.Model{ID: id}})
	if dbResponse.Error != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return nil
}

func NewQuestRepository(database *gorm.DB) QuestRepository {
	return QuestRepository{database}
}