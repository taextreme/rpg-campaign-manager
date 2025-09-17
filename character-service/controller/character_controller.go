package controller

import (
	"character-service/model"
	"character-service/service"
	"common/auth"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

// Contain Character APIs handler functions
type CharacterController struct {
	Service service.CharacterService
}

// Get Every Public Character Data API.
// Calling service to receive every public character data.
// Return echo response base on return value from service.
func (con CharacterController) GetAllPublicCharacters(ctx echo.Context) error {
	respData, errResp := con.Service.GetAllPublicCharacters()
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Get Every Character Data API.
// Calling service to receive every character data.
// Return echo response base on return value from service.
func (con CharacterController) GetAllCharacters(ctx echo.Context) error {
	respData, errResp := con.Service.GetAllCharacters()
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Get Every Class Data API.
// Calling service to receive every class data.
// Return echo response base on return value from service.
func (con CharacterController) GetAllClasses(ctx echo.Context) error {
	respData, errResp := con.Service.GetAllClasses()
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Get Every Race Data API.
// Calling service to receive every race data.
// Return echo response base on return value from service.
func (con CharacterController) GetAllRaces(ctx echo.Context) error {
	respData, errResp := con.Service.GetAllRaces()
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Create Character API.
// Receive and validate create character request and send to service.
// Return echo response base on return value from service.
func (con CharacterController) CreateCharacter(ctx echo.Context) error {
	var request model.CreateCharacterRequest
	if err := ctx.Bind(&request); err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	if err := ctx.Validate(request); err != nil {
		log.Error(err)
		return err
	}
	respData, errResp := con.Service.CreateCharacter(request)
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Get Character Data by Id API.
// Receive Character ID string via path parameter and convert to uint.
// Sending the Character ID to service to receive a character data.
// Return echo response base on return value from service.
func (con CharacterController) GetCharacterById(ctx echo.Context) error {
	param := ctx.Param("characterId")
	id, err := strconv.ParseUint(param, 10, 64)
	if err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	respData, errResp := con.Service.GetCharacterById(uint(id))
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Update Character Data API.
// Receive user ID via user auth token.
// Receive and validate update character request.
// Sending the user ID and request to service to update a character data.
// Return echo response base on return value from service.
func (con CharacterController) UpdateCharacter(ctx echo.Context) error {
	claims, _ := ctx.Get("claims").(*auth.UserAuthClaims)
	userId := claims.UserID
	var request model.UpdateCharacterRequest
	if err := ctx.Bind(&request); err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	if err := ctx.Validate(request); err != nil {
		log.Error(err)
		return err
	}
	respData, errResp := con.Service.UpdateCharacter(userId, request)
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Delete Character Data API.
// Receive user ID via user auth token.
// Receive Character ID string via path parameter and convert to uint.
// Sending the user ID and character ID to service to delete a character data.
// Return echo response base on return value from service.
func (con CharacterController) DeleteCharacterById(ctx echo.Context) error {
	claims, _ := ctx.Get("claims").(*auth.UserAuthClaims)
	userId := claims.UserID
	param := ctx.Param("characterId")
	id, err := strconv.ParseUint(param, 10, 64)
	if err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	errResp := con.Service.DeleteCharacterById(userId, uint(id))
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.String(http.StatusOK, "Delete Character Success")
}

// Create Class Data API.
// Receive and validate create class request.
// Sending the request to service to create a class data.
// Return echo response base on return value from service.
func (con CharacterController) CreateCharacterClass(ctx echo.Context) error {
	var request model.CreateCharacterDetailRequest
	if err := ctx.Bind(&request); err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	if err := ctx.Validate(request); err != nil {
		log.Error(err)
		return err
	}
	respData, errResp := con.Service.CreateCharacterClass(request)
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Create Race Data API.
// Receive and validate create race request.
// Sending the request to service to create a race data.
// Return echo response base on return value from service.
func (con CharacterController) CreateCharacterRace(ctx echo.Context) error {
	var request model.CreateCharacterDetailRequest
	if err := ctx.Bind(&request); err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	if err := ctx.Validate(request); err != nil {
		log.Error(err)
		return err
	}
	respData, errResp := con.Service.CreateCharacterRace(request)
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Update Class Data API.
// Receive and validate update class request.
// Sending the request to service to update a class data.
// Return echo response base on return value from service.
func (con CharacterController) UpdateCharacterClass(ctx echo.Context) error {
	var request model.UpdateCharacterDetailRequest
	if err := ctx.Bind(&request); err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	if err := ctx.Validate(request); err != nil {
		log.Error(err)
		return err
	}
	respData, errResp := con.Service.UpdateCharacterClass(request)
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Update Race Data API.
// Receive and validate update race request.
// Sending the request to service to update a race data.
// Return echo response base on return value from service.
func (con CharacterController) UpdateCharacterRace(ctx echo.Context) error {
	var request model.UpdateCharacterDetailRequest
	if err := ctx.Bind(&request); err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	if err := ctx.Validate(request); err != nil {
		log.Error(err)
		return err
	}
	respData, errResp := con.Service.UpdateCharacterRace(request)
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Delete Class Data API.
// Receive Class ID string via path parameter and convert to uint.
// Sending the Class ID to service to delete a class data.
// Return echo response base on return value from service.
func (con CharacterController) DeleteCharacterClassById(ctx echo.Context) error {
	param := ctx.Param("classId")
	id, err := strconv.ParseUint(param, 10, 64)
	if err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	errResp := con.Service.DeleteCharacterClassById(uint(id))
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.String(http.StatusOK, "Delete Character Class Success")
}

// Delete Race Data API.
// Receive Race ID string via path parameter and convert to uint.
// Sending the Race ID to service to delete a class data.
// Return echo response base on return value from service.
func (con CharacterController) DeleteCharacterRaceById(ctx echo.Context) error {
	param := ctx.Param("classId")
	id, err := strconv.ParseUint(param, 10, 64)
	if err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	errResp := con.Service.DeleteCharacterRaceById(uint(id))
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.String(http.StatusOK, "Delete Character Race Success")
}
