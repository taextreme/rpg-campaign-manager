package service

import (
	"common/entity"
	"user-service/model"
	"user-service/repository"

	"github.com/labstack/echo/v4"
)

// Contain All User Service Functions and a user repository
type UserService struct {
	userRepository repository.UserRepository
}

// Service Logic for create a user.
// Create user entity using username and MD5 Hash password from the request.
// Send Entity to user repository to create user data.
// Return Response or error from repository.
func (svc UserService) CreateUser(request model.CreateUserRequest) (*model.CreateUserResponse, *echo.HTTPError) {
	userEntity := entity.User{UserName: request.UserName, Password: GetMd5Hash(request.Password), IsAdmin: request.IsAdmin}
	result, err := svc.userRepository.CreateUser(userEntity)
	if err != nil {
		return nil, err
	}
	return &model.CreateUserResponse{UserID: result.ID, UserName: result.UserName}, nil
}

// Service Logic for Get All User Data.
// Map user entities data to a list of username for response.
// Return Response or error from repository.
func (svc UserService) GetAllUsers() (*model.GetAllUsersResponse, *echo.HTTPError) {
	users, err := svc.userRepository.FindAllUser()
	if err != nil {
		return nil, err
	}
	var result []model.User
	for _, entity := range *users {
		result = append(result, model.User{UserName: entity.UserName})
	}
	return &model.GetAllUsersResponse{Users: result}, nil
}

func NewUserService(userRepository repository.UserRepository) UserService {
	return UserService{userRepository}
}
