package controller

import (
	"net/http"
	"user-service/model"
	"user-service/service"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

// Contain User APIs handler functions
type UserController struct {
	Service service.UserService
}

// Create User API.
// Receive and validate create user request and send to service.
// Return echo response base on return value from service.
func (con UserController) CreateUser(ctx echo.Context) error {
	var request model.CreateUserRequest
	if err := ctx.Bind(&request); err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	if err := ctx.Validate(request); err != nil {
		log.Error(err)
		return err
	}
	respData, errResp := con.Service.CreateUser(request)
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Get Every User Data API.
// Calling service to receive every user data.
// Return echo response base on return value from service.
func (con UserController) GetAllUsers(ctx echo.Context) error {
	respData, errResp := con.Service.GetAllUsers()
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}
