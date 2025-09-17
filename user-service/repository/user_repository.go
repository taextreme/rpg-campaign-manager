package repository

import (
	"common/entity"
	"net/http"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

// For Communicating with a database.
// Access User Table.
type UserRepository struct {
	db *gorm.DB
}

// Function for Insert new user data.
// Insert new User data.
// Return user entity contain USER ID or an error.
func (repo UserRepository) CreateUser(entity entity.User) (*entity.User, *echo.HTTPError) {
	dbResponse := repo.db.Create(&entity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &entity, nil
}

// Function for Finding user data using user ID.
// Query One User with User ID.
// Return user entity data or an error.
func (repo UserRepository) FindUserById(id uint) (*entity.User, *echo.HTTPError) {
	var userEntity entity.User
	dbResponse := repo.db.Where(entity.User{Model: gorm.Model{ID: id}}).First(&userEntity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &userEntity, nil
}

// Function for Finding user data using username.
// Query One User with Username.
// Return user entity data or an error.
func (repo UserRepository) FindUserByUserName(username string) (*entity.User, *echo.HTTPError) {
	var userEntity entity.User
	dbResponse := repo.db.Where(entity.User{UserName: username}).First(&userEntity)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &userEntity, nil
}

// Function for Finding all user data.
// Query All Users.
// Return user entity data or an error.
func (repo UserRepository) FindAllUser() (*[]entity.User, *echo.HTTPError) {
	var users []entity.User
	dbResponse := repo.db.Find(&users)
	if dbResponse.Error != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, dbResponse.Error.Error())
	}
	return &users, nil
}

func NewUserRepository(database *gorm.DB) UserRepository {
	return UserRepository{database}
}
