package main

import (
	"net/http"

	"apartman-yonetim/internal/config"
	"apartman-yonetim/internal/database"
	"apartman-yonetim/internal/handlers"
	"apartman-yonetim/internal/middleware"
	"apartman-yonetim/internal/repository"
	"apartman-yonetim/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	db := database.Connect(cfg)

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	if err := sqlDB.Ping(); err != nil {
		panic(err)
	}

	daireRepository := repository.NewDaireRepository(db)
	daireService := services.NewDaireService(daireRepository)
	daireHandler := handlers.NewDaireHandler(daireService)

	kullaniciRepository := repository.NewKullaniciRepository(db)
	authService := services.NewAuthService(kullaniciRepository, cfg.JWTSecret)
	authHandler := handlers.NewAuthHandler(authService)

	gin.SetMode(cfg.GinMode)

	router := gin.Default()
	router.SetTrustedProxies(nil)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	router.POST("/login", authHandler.Login)
	router.GET("/me", middleware.AuthRequired(cfg.JWTSecret), authHandler.Me)
	router.GET("/daireler", daireHandler.ListDaireler)

	router.Run(":8080")
}
