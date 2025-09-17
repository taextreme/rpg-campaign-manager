package main

import (
	"character-service/config"
	"character-service/controller"
	"character-service/repository"
	"character-service/service"
	"common/auth"
	"common/validation"
	"net/http"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"
)

func main() {
	// Context Load
	config.ContextLoad()
	config.DatabaseInit()
	config.Migration()

	// Controller Set Up
	db := config.Database()
	characterController := controller.CharacterController{Service: service.NewCharacterService(repository.NewCharacterRepository(db))}

	// Set Up Application with Logger and Validator
	app := echo.New()
	app.Use(middleware.Logger())
	app.Validator = &validation.RequestValidator{Validator: validator.New()}

	// Set Up Public Apis routes
	publicGroup := app.Group("/api/v0")
	publicGroup.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Hello, Character Service!") // For Testing Purpose
	})
	publicGroup.GET("/character/classes", characterController.GetAllClasses)   // Api for Get Classess
	publicGroup.GET("/character/races", characterController.GetAllRaces)       // Api for Get Races
	publicGroup.GET("/characters", characterController.GetAllPublicCharacters) // Api for Get Public Character

	// Set Up Private Apis routes for User with Authentication Token
	// Set Jwt Middleware for authentication
	privateGroup := app.Group("/api/v1", auth.JWTMiddleware([]byte(os.Getenv("JWT_SECRET"))))
	privateGroup.GET("/characters", characterController.GetAllCharacters)                   // Api for Get All Character
	privateGroup.POST("/character", characterController.CreateCharacter)                    // Api for Create a Character
	privateGroup.GET("/character/:characterId", characterController.GetCharacterById)       // Api for Get Character by Id
	privateGroup.PUT("/character", characterController.UpdateCharacter)                     // Api for Update a Character
	privateGroup.DELETE("/character/:characterId", characterController.DeleteCharacterById) // Api for Delete a Character

	// Set Up Private Apis routes for Admin user
	// Set Up Jwt Middleware for authentication
	// Set Up Middleware for checking admin status
	adminGroup := app.Group("/admin/v1", auth.JWTMiddleware([]byte(os.Getenv("JWT_SECRET"))))
	adminGroup.Use(auth.AdminRequired)
	adminGroup.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Hello, Admin Character Service!") // For Testing Purpose
	})
	adminGroup.POST("/character/class", characterController.CreateCharacterClass)                // Api for Create a Class
	adminGroup.POST("/character/race", characterController.CreateCharacterRace)                  // Api for Create a Race
	adminGroup.PUT("/character/class", characterController.UpdateCharacterClass)                 // Api for Update a Class
	adminGroup.PUT("/character/race", characterController.UpdateCharacterRace)                   // Api for Update a Race
	adminGroup.DELETE("/character/class/:classId", characterController.DeleteCharacterClassById) // Api for Delete a Class
	adminGroup.DELETE("/character/race/:raceId", characterController.DeleteCharacterRaceById)    // Api for Delete a Race

	log.Fatal(app.Start(":1322")) // Start the application on port 1322
}
