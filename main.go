package main

import (
	"be-dummy/domains"
	"be-dummy/pkg/config"
	"be-dummy/pkg/delivery"
	"be-dummy/pkg/repository"
	"be-dummy/pkg/usecase"
	"log"

	"github.com/joho/godotenv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"gorm.io/gorm"
)

// @title Library API
// @version 1.0
// @description This is a library management API.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host geeksfarm-be.stagingapps.net
// @BasePath /
// @schemes https http

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Gagal load file .env")
	}
	
	// Inisialisasi koneksi database
	db := config.ConnectDB()
	if db == nil {
		log.Fatal("Database connection failed")
	}
	log.Println("Database connection successfully")

	// Inisialisasi Echo
	e := echo.New()


	// Migrasi database
	migrate(db)


	// Inisialisasi modul
	initModules(e, db)

		// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{
			"http://127.0.0.1:3000",
			"http://localhost:3000",
			"http://localhost:3001",
			"http://localhost:3002",
			"http://192.168.56.1:3000",
		},
		AllowMethods:     []string{echo.GET, echo.POST, echo.PUT, echo.OPTIONS, echo.DELETE},
		AllowHeaders:     []string{echo.HeaderAuthorization, echo.HeaderContentType, "X-Requested-With"},
		AllowCredentials: true,
	}))

	// Start server
	e.Logger.Fatal(e.Start(":8002"))
}


func migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&domains.User{},
		&domains.Course{},
		&domains.Participants{},
		&domains.Session{},
		&domains.Assignment{},
	)
	if err != nil {
		log.Fatalf("Error in database migration: %v", err)
	}
	log.Println("Database migration completed!")
}

func initModules(e *echo.Echo, db *gorm.DB) {
	// User Module
	userRepo := repository.NewGenericRepository[domains.User](db)
	userUsecase := usecase.NewUserUsecase(userRepo)
	delivery.NewUserHandler(e, userUsecase)

	// Course Module
	courseRepo := repository.NewGenericRepository[domains.Course](db)
	courseUsecase := usecase.NewCourseUsecase(courseRepo)
	delivery.NewCourseHandler(e, courseUsecase)

	// Participants Module
	participantsRepo := repository.NewGenericRepository[domains.Participants](db)
	participantsUsecase := usecase.NewParticipantsUsecase(participantsRepo)
	delivery.NewParticipantsHandler(e, participantsUsecase)

	// Session Module
	sessionRepo := repository.NewGenericRepository[domains.Session](db)
	sessionUsecase := usecase.NewSessionUsecase(sessionRepo)
	delivery.NewSessionHandler(e, sessionUsecase)

	// Assignment Module
	assignmentRepo := repository.NewGenericRepository[domains.Assignment](db)
	assignmentUsecase := usecase.NewAssignmentUsecase(assignmentRepo)
	delivery.NewAssignmentHandler(e, assignmentUsecase)
}
