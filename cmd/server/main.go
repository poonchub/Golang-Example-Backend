// @title Golang Example Backend API
// @version 1.0
// @description REST API using Gin + GORM + PostgreSQL
// @description This API provides authentication and user management features.

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

package main

import (
    "fmt"
    "log"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"

    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/config"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/handlers"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/repositories"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/routes"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/services"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/utils"

    _ "github.com/poonchub_nanawan/Golong-Example-Backend/docs"
)

func main() {
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found, reading configuration from environment")
    }

    cfg, err := config.LoadConfig()
    if err != nil {
        log.Fatalf("failed to load configuration: %v", err)
    }

    db, err := config.ConnectDatabase(cfg)
    if err != nil {
        log.Fatalf("failed to connect to database: %v", err)
    }

    jwtProvider := utils.NewJWTProvider(cfg.JWTSecret, cfg.JWTExpiresIn)

    userRepository := repositories.NewUserRepository(db)
    authService := services.NewAuthService(userRepository, jwtProvider)
    userService := services.NewUserService(userRepository)

    authHandler := handlers.NewAuthHandler(authService)
    userHandler := handlers.NewUserHandler(userService)

    router := routes.SetupRouter(authHandler, userHandler)
    router.Use(gin.Recovery())

    port := cfg.ServerPort
    if port == "" {
        port = "8080"
    }

    log.Printf("Server is running on port %s", port)
    if err := router.Run(fmt.Sprintf(":%s", port)); err != nil {
        log.Fatalf("failed to run server: %v", err)
    }
}
