package main

import (
	"common/auth"
	"common/validation"
	"net/http"
	"os"
	"quest-service/config"
	"quest-service/controller"
	"quest-service/repository"
	"quest-service/service"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"
)

func main() {
	// Context Load and Database Set Up
	config.ContextLoad()
	config.DatabaseInit()
	config.Migration()

	// Controller Set Up
	db := config.Database()
	questController := controller.QuestController{Service: service.NewQuestService(repository.NewQuestRepository(db))}

	// Set Up Application with Logger and Validator
	app := echo.New()
	app.Use(middleware.Logger())
	app.Validator = &validation.RequestValidator{Validator: validator.New()}

	// Set Up Public Apis routes
	publicGroup := app.Group("/api/v0")
	publicGroup.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Hello, Quest Service!") // For Testing Purpose
	})
	publicGroup.GET("/quests", questController.GetAllPublicQuests)       // Api to get all public quest
	publicGroup.GET("/difficulties", questController.GetAllDifficulties) // Api to get all difficulties

	// Set Up Private Apis routes for User with Authentication Token
	// Set Jwt Middleware for authentication
	privateGroup := app.Group("/api/v1", auth.JWTMiddleware([]byte(os.Getenv("JWT_SECRET")))) // Add Jwt Middleware for Authentication
	privateGroup.GET("/quests", questController.GetAllQuests)                                 // Api to get all quest
	privateGroup.POST("/quest", questController.CreateQuest)                                  // Api to create a quest
	privateGroup.GET("/quest/:questId", questController.GetQuestById)                         // Api to get a quest by Id
	privateGroup.PUT("/quest", questController.UpdateQuest)                                   // Api to update a quest
	privateGroup.DELETE("/quest/:questId", questController.DeleteQuestById)                   // Api to delete a quest by Id

	// Set Up Private Apis routes for Admin user
	// Set Up Jwt Middleware for authentication
	// Set Up Middleware for checking admin status
	adminGroup := app.Group("/admin/v1", auth.JWTMiddleware([]byte(os.Getenv("JWT_SECRET"))))
	adminGroup.Use(auth.AdminRequired)
	adminGroup.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Hello, Admin Quest Service!") // For Testing Purpose
	})
	adminGroup.POST("/quest/difficulty", questController.CreateDifficulty)                // Api to create a new difficulty
	adminGroup.PUT("/quest/difficulty", questController.UpdateDifficulty)                 // Api to update a difficulty
	adminGroup.DELETE("/quest/class/:difficultyId", questController.DeleteDifficultyById) // Api to delete a difficulty by id

	// Application Start
	log.Fatal(app.Start(":1323"))
}
