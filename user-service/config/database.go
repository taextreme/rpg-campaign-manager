package config

import (
	"fmt"
	"os"
	"user-service/service"

	"common/entity"

	"github.com/labstack/gommon/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var database *gorm.DB

// Load Database environment variable.
// And use them to connect to PostgreSQL database.
// Using libraries from Gorm gorm.io/gorm.
func DatabaseInit() {
	var err error
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta", host, user, password, dbName, port)
	database, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	dbGorm, err := database.DB()
	if err != nil {
		log.Fatal(err)
	}
	err = dbGorm.Ping()
	if err != nil {
		log.Fatal(err)
	}

	log.Info("Successfully connected to PostgreSQL database")
}

// For Data Migration purpose.
// Create a user data table and add admin user.
func Migration() {
	err := database.AutoMigrate(&entity.User{})
	if err != nil {
		log.Fatal(err)
	}
	database.Clauses(clause.OnConflict{DoNothing: true}).Create(&entity.User{UserName: "admin", Password: service.GetMd5Hash("adminPassword"), IsAdmin: true, Characters: []entity.Character{}})
	log.Info("Successful database migration")
}

// For Database Object Access.
func Database() *gorm.DB {
	return database
}
