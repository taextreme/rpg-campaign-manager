package repository

import (
	"common/entity"
	"net/http"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

// For Communicating with a database.
// Access Character, Class and Race Table.
type CharacterRepository struct {
	db *gorm.DB
}

// Function for finding all public character data.
// Query All character data where isPrivate is false.
// Return list of character data or an error.
func (repo CharacterRepository) FindAllPublicCharacter() (*[]entity.Character, *echo.HTTPError) {
	var chars []entity.Character
	dbResponse := repo.db.Where(entity.Character{IsPrivate: false}).Find(&chars)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &chars, nil
}

// Function for finding all character data.
// Query All character data.
// Return list of character data or an error.
func (repo CharacterRepository) FindAllCharacter() (*[]entity.Character, *echo.HTTPError) {
	var chars []entity.Character
	dbResponse := repo.db.Find(&chars)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &chars, nil
}

// Function for finding all class data.
// Query All class data.
// Return list of class data or an error.
func (repo CharacterRepository) FindAllClass() (*[]entity.CharacterClass, *echo.HTTPError) {
	var classes []entity.CharacterClass
	dbResponse := repo.db.Find(&classes)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &classes, nil
}

// Function for finding a class data by id.
// Query a class data where id is input id.
// Return class data or an error.
func (repo CharacterRepository) FindClassById(id uint) (*entity.CharacterClass, *echo.HTTPError) {
	var entity entity.CharacterClass
	dbResponse := repo.db.Where("id = ?", id).Find(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for finding all race data.
// Query All race data.
// Return list of race data or an error.
func (repo CharacterRepository) FindAllRace() (*[]entity.CharacterRace, *echo.HTTPError) {
	var races []entity.CharacterRace
	dbResponse := repo.db.Find(&races)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &races, nil
}

// Function for finding a race data by id.
// Query a race data where id is input id.
// Return races data or an error.
func (repo CharacterRepository) FindRaceById(id uint) (*entity.CharacterRace, *echo.HTTPError) {
	var entity entity.CharacterRace
	dbResponse := repo.db.Where("id = ?", id).Find(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for create a new character data.
// Insert new character data into the database.
// Return character data with ID or an error.
func (repo CharacterRepository) CreateCharacter(entity entity.Character) (*entity.Character, *echo.HTTPError) {
	dbResponse := repo.db.Create(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for finding a character data by id.
// Query a character data where id is input id and join with class and race data.
// Return character data or an error.
func (repo CharacterRepository) FindCharacterById(id uint) (*entity.Character, *echo.HTTPError) {
	var entity entity.Character
	dbResponse := repo.db.Preload("Class").Preload("Race").Where("id = ?", id).Find(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for updating a character data.
// Upsert a new character data into the database.
// Return character data or an error.
func (repo CharacterRepository) UpdateCharacter(entity entity.Character) (*entity.Character, *echo.HTTPError) {
	dbResponse := repo.db.Save(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for deleting a character data.
// Hard Delete a character data from the database using Id.
// Return nil or an error.
func (repo CharacterRepository) DeleteCharacterById(id uint) *echo.HTTPError {
	dbResponse := repo.db.Unscoped().Delete(&entity.Character{Model: gorm.Model{ID: id}})
	if dbResponse.Error != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return nil
}

// Function for create a new class data.
// Insert new class data into the database.
// Return class data with ID or an error.
func (repo CharacterRepository) CreateCharacterClass(entity entity.CharacterClass) (*entity.CharacterClass, *echo.HTTPError) {
	dbResponse := repo.db.Create(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for create a new race data.
// Insert new race data into the database.
// Return race data with ID or an error.
func (repo CharacterRepository) CreateCharacterRace(entity entity.CharacterRace) (*entity.CharacterRace, *echo.HTTPError) {
	dbResponse := repo.db.Create(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for updating a class data.
// Upsert a new class data into the database.
// Return class data or an error.
func (repo CharacterRepository) UpdateCharacterClass(entity entity.CharacterClass) (*entity.CharacterClass, *echo.HTTPError) {
	dbResponse := repo.db.Save(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for updating a race data.
// Upsert a new race data into the database.
// Return race data or an error.
func (repo CharacterRepository) UpdateCharacterRace(entity entity.CharacterRace) (*entity.CharacterRace, *echo.HTTPError) {
	dbResponse := repo.db.Save(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for soft delete a class data.
// Query a class data using id.
// Update isActive boolean to false.
// Soft Delete a class data.
// Return nil or an error.
func (repo CharacterRepository) DeleteCharacterClassById(id uint) *echo.HTTPError {
	dbResponse := repo.db.Model(&entity.CharacterClass{}).Where("id = ?", id).Update("is_active", false)
	if dbResponse.Error != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	dbResponse = repo.db.Delete(&entity.CharacterClass{Model: gorm.Model{ID: id}})
	if dbResponse.Error != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return nil
}

// Function for soft delete a race data.
// Query a race  data using id.
// Update isActive boolean to false.
// Soft Delete a race data.
// Return nil or an error.
func (repo CharacterRepository) DeleteCharacterRaceById(id uint) *echo.HTTPError{
	dbResponse := repo.db.Model(&entity.CharacterRace{}).Where("id = ?", id).Update("is_active", false)
	if dbResponse.Error != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	dbResponse = repo.db.Delete(&entity.CharacterRace{Model: gorm.Model{ID: id}})
	if dbResponse.Error != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return nil
}

func NewCharacterRepository(database *gorm.DB) CharacterRepository {
	return CharacterRepository{database}
}
