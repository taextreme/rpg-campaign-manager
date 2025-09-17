package main

import (
	"common/auth"
	"common/validation"
	"net/http"
	"os"
	"user-service/config"
	"user-service/controller"
	"user-service/repository"
	"user-service/service"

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
	userRepo := repository.NewUserRepository(db)
	userController := controller.UserController{Service: service.NewUserService(userRepo)}
	authController := controller.AuthController{Service: service.NewAuthService(userRepo)}

	// Set Up Application with Logger and Validator
	app := echo.New()
	app.Use(middleware.Logger())
	app.Validator = &validation.RequestValidator{Validator: validator.New()}

	// Set Up Public Apis routes
	publicGroup := app.Group("/api/v0")
	publicGroup.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Hello, User Service!") // APi For Testing Purpose
	})
	publicGroup.POST("/register", userController.CreateUser) // Create Account Api
	publicGroup.POST("/login", authController.Login) // Login Api

	// Set Up Private Apis routes for User with Authentication Token
	// Set Up Jwt Middleware for authentication
	privateGroup := app.Group("/api/v1", auth.JWTMiddleware([]byte(os.Getenv("JWT_SECRET"))))
	privateGroup.GET("/users", userController.GetAllUsers) // Api for getting all user
	privateGroup.GET("/isAdmin", authController.IsAdmin) // Api For Testing Purpose

	log.Fatal(app.Start(":1321")) // Start the application on port 1321
}
