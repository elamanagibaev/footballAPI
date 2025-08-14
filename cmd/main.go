package main

import (
	"log"
	"projectAPI/internal/db"
	"projectAPI/internal/handler"
	"projectAPI/internal/repository"
	"projectAPI/internal/service"

	_ "projectAPI/docs"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Ошибка конфига: %v", err)
	}

	database := db.Init()

	// Репозитории
	clubRepo := repository.NewClubRepo(database)
	playerRepo := repository.NewPlayerRepo(database)
	matchRepo := repository.NewMatchRepo(database)

	// Сервисы
	clubSvc := service.NewClubService(clubRepo, viper.GetString("api.key"), viper.GetString("api.host"))
	playerSvc := service.NewPlayerService(playerRepo, viper.GetString("api.key"), viper.GetString("api.host"))
	matchSvc := service.NewMatchService(matchRepo, viper.GetString("api.key"), viper.GetString("api.host"))

	// Хэндлеры
	clubHandler := handler.NewClubHandler(clubSvc)
	playerHandler := handler.NewPlayerHandler(playerSvc)
	matchHandler := handler.NewMatchHandler(matchSvc)

	router := gin.Default()
	router.GET("/club/:name", clubHandler.GetClub)
	router.DELETE("/club/:name", clubHandler.DeleteClub)
	router.GET("/players", playerHandler.GetPlayers)
	router.GET("/matches", matchHandler.GetMatches)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	port := viper.GetString("port")
	if port == "" {
		port = "8080"
	}
	router.Run(":" + port)
}
