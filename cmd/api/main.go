package main

import (
	"net/http"

	"apartman-yonetim/internal/config"
	"apartman-yonetim/internal/database"
	"apartman-yonetim/internal/handlers"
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

	gin.SetMode(cfg.GinMode)

	router := gin.Default()
	router.SetTrustedProxies(nil)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	router.GET("/daireler", daireHandler.ListDaireler)

	router.Run(":8080")
}
