package controller

import (
	"common/auth"
	"net/http"
	"quest-service/model"
	"quest-service/service"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

// Contain Quest APIs handler functions
type QuestController struct {
	Service service.QuestService
}

// Get Every Public Quest Data API.
// Calling service to receive every public quest data.
// Return echo response base on return value from service.
func (con QuestController) GetAllPublicQuests(ctx echo.Context) error {
	respData, errResp := con.Service.GetAllPublicQuests()
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Get Every Quest Data API.
// Calling service to receive every quest data.
// Return echo response base on return value from service.
func (con QuestController) GetAllQuests(ctx echo.Context) error {
	respData, errResp := con.Service.GetAllQuests()
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Get Every Difficulty Data API.
// Calling service to receive every difficulty data.
// Return echo response base on return value from service.
func (con QuestController) GetAllDifficulties(ctx echo.Context) error {
	respData, errResp := con.Service.GetAllDifficulties()
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Create Quest API.
// Receive and validate create quest request and send to service.
// Return echo response base on return value from service.
func (con QuestController) CreateQuest(ctx echo.Context) error {
	var request model.CreateQuestRequest
	if err := ctx.Bind(&request); err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	if err := ctx.Validate(request); err != nil {
		log.Error(err)
		return err
	}
	respData, errResp := con.Service.CreateQuest(request)
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Get Quest Data by Id API.
// Receive Quest ID string via path parameter and convert to uint.
// Sending the Quest ID to service to receive a quest data.
// Return echo response base on return value from service.
func (con QuestController) GetQuestById(ctx echo.Context) error {
	param := ctx.Param("questId")
	id, err := strconv.ParseUint(param, 10, 64)
	if err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	respData, errResp := con.Service.GetQuestById(uint(id))
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Update Quest Data API.
// Receive user ID via user auth token.
// Receive and validate update quest request.
// Sending the quest ID and request to service to update a quest data.
// Return echo response base on return value from service.
func (con QuestController) UpdateQuest(ctx echo.Context) error {
	claims, _ := ctx.Get("claims").(*auth.UserAuthClaims)
	userId := claims.UserID
	var request model.UpdateQuestRequest
	if err := ctx.Bind(&request); err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	if err := ctx.Validate(request); err != nil {
		log.Error(err)
		return err
	}
	respData, errResp := con.Service.UpdateQuest(userId, request)
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Delete Quest Data API.
// Receive user ID via user auth token.
// Receive Quest ID string via path parameter and convert to uint.
// Sending the user ID and quest ID to service to delete a character data.
// Return echo response base on return value from service.
func (con QuestController) DeleteQuestById(ctx echo.Context) error {
	claims, _ := ctx.Get("claims").(*auth.UserAuthClaims)
	userId := claims.UserID
	param := ctx.Param("questId")
	id, err := strconv.ParseUint(param, 10, 64)
	if err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	errResp := con.Service.DeleteQuestById(userId, uint(id))
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.String(http.StatusOK, "Delete Quest Success")
}

// Create Difficulty Data API.
// Receive and validate create difficulty request.
// Sending the request to service to create a difficulty data.
// Return echo response base on return value from service.
func (con QuestController) CreateDifficulty(ctx echo.Context) error {
	var request model.CreateDifficultyRequest
	if err := ctx.Bind(&request); err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	if err := ctx.Validate(request); err != nil {
		log.Error(err)
		return err
	}
	respData, errResp := con.Service.CreateDifficulty(request)
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Update Difficulty Data API.
// Receive and validate update difficulty request.
// Sending the request to service to update a difficulty data.
// Return echo response base on return value from service.
func (con QuestController) UpdateDifficulty(ctx echo.Context) error {
	var request model.UpdateDifficultyRequest
	if err := ctx.Bind(&request); err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	if err := ctx.Validate(request); err != nil {
		log.Error(err)
		return err
	}
	respData, errResp := con.Service.UpdateDifficulty(request)
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.JSON(http.StatusOK, respData)
}

// Delete Difficulty Data API.
// Receive Difficulty ID string via path parameter and convert to uint.
// Sending the Difficulty ID to service to delete a class data.
// Return echo response base on return value from service.
func (con QuestController) DeleteDifficultyById(ctx echo.Context) error {
	param := ctx.Param("difficultyId")
	id, err := strconv.ParseUint(param, 10, 64)
	if err != nil {
		log.Error(err)
		return echo.ErrBadRequest
	}
	errResp := con.Service.DeleteDifficultyById(uint(id))
	if errResp != nil {
		return ctx.JSON(errResp.Code, errResp.Message)
	}
	return ctx.String(http.StatusOK, "Delete Character Class Success")
}
