package controller

import (
	"common/auth"
	"net/http"
	"user-service/model"
	"user-service/service"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

// Contain Authenticate APIs handler functions
type AuthController struct {
	Service service.AuthService
}

// Login API.
// Receive and validate Login request and send to login service.
// Return echo response base on return value from service.
func (con AuthController) Login(ctx echo.Context) error {
	var request model.LoginRequest
	if err := ctx.Bind(&request); err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	if err := ctx.Validate(request); err != nil {
		log.Error(err)
		return err
	}
	respData, errResp := con.Service.Login(request)
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, map[string]string{
		"token": *respData,
	})
}

// For testing Access Token Admin status.
func (con AuthController) IsAdmin(ctx echo.Context) error {
	isAdmin := auth.IsAdmin(ctx)
	return ctx.JSON(http.StatusOK, map[string]bool{
		"isAdmin": isAdmin,
	})
}
