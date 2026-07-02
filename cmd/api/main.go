package main

import (
	"net/http"

	"apartman-yonetim/internal/config"
	"apartman-yonetim/internal/database"
	"apartman-yonetim/internal/handlers"
	"apartman-yonetim/internal/middleware"
	"apartman-yonetim/internal/repository"
	"apartman-yonetim/internal/services"

	"github.com/gin-contrib/cors"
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

	aidatRepository := repository.NewAidatRepository(db)
	aidatService := services.NewAidatService(aidatRepository, daireRepository, kullaniciRepository)
	aidatHandler := handlers.NewAidatHandler(aidatService)

	talepRepository := repository.NewTalepRepository(db)
	talepYorumuRepository := repository.NewTalepYorumuRepository(db)
	talepService := services.NewTalepService(talepRepository, talepYorumuRepository, kullaniciRepository)
	talepHandler := handlers.NewTalepHandler(talepService)

	duyuruRepository := repository.NewDuyuruRepository(db)
	duyuruService := services.NewDuyuruService(duyuruRepository)
	duyuruHandler := handlers.NewDuyuruHandler(duyuruService)

	kullaniciService := services.NewKullaniciService(kullaniciRepository)
	kullaniciHandler := handlers.NewKullaniciHandler(kullaniciService)

	gin.SetMode(cfg.GinMode)

	router := gin.Default()
	router.SetTrustedProxies(nil)
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.FrontendOrigin},
		AllowMethods:     []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	router.POST("/login", authHandler.Login)
	router.GET("/me", middleware.AuthRequired(cfg.JWTSecret), authHandler.Me)

	router.GET("/daireler", daireHandler.ListDaireler)
	router.GET("/daireler/:id", daireHandler.GetDaire)

	daireYonetimi := router.Group("/daireler", middleware.AuthRequired(cfg.JWTSecret), middleware.RequireRole("yonetici"))
	{
		daireYonetimi.POST("", daireHandler.CreateDaire)
		daireYonetimi.PATCH("/:id", daireHandler.UpdateDaire)
		daireYonetimi.DELETE("/:id", daireHandler.DeleteDaire)
	}

	router.GET("/aidatlar", middleware.AuthRequired(cfg.JWTSecret), aidatHandler.ListAidatlar)

	aidatYonetimi := router.Group("/aidatlar", middleware.AuthRequired(cfg.JWTSecret), middleware.RequireRole("yonetici"))
	{
		aidatYonetimi.POST("", aidatHandler.CreateAidat)
		aidatYonetimi.POST("/topluca", aidatHandler.CreateAidatToplu)
		aidatYonetimi.PATCH("/:id", aidatHandler.UpdateOdemeDurumu)
		aidatYonetimi.DELETE("/:id", aidatHandler.DeleteAidat)
	}

	talepler := router.Group("/talepler", middleware.AuthRequired(cfg.JWTSecret))
	{
		talepler.GET("", talepHandler.ListTalepler)
		talepler.GET("/:id", talepHandler.GetTalep)
		talepler.POST("", talepHandler.CreateTalep)
		talepler.POST("/:id/yorumlar", talepHandler.CreateYorum)
	}

	talepYonetimi := router.Group("/talepler", middleware.AuthRequired(cfg.JWTSecret), middleware.RequireRole("yonetici"))
	{
		talepYonetimi.PATCH("/:id", talepHandler.UpdateDurum)
	}

	router.GET("/duyurular", duyuruHandler.ListDuyurular)

	duyuruYonetimi := router.Group("/duyurular", middleware.AuthRequired(cfg.JWTSecret), middleware.RequireRole("yonetici"))
	{
		duyuruYonetimi.POST("", duyuruHandler.CreateDuyuru)
		duyuruYonetimi.DELETE("/:id", duyuruHandler.DeleteDuyuru)
	}

	router.PATCH("/me/sifre", middleware.AuthRequired(cfg.JWTSecret), kullaniciHandler.SifreDegistir)

	kullaniciYonetimi := router.Group("/kullanicilar", middleware.AuthRequired(cfg.JWTSecret), middleware.RequireRole("yonetici"))
	{
		kullaniciYonetimi.GET("", kullaniciHandler.ListKullanicilar)
		kullaniciYonetimi.POST("", kullaniciHandler.CreateKullanici)
		kullaniciYonetimi.PATCH("/:id", kullaniciHandler.UpdateKullanici)
		kullaniciYonetimi.DELETE("/:id", kullaniciHandler.DeleteKullanici)
		kullaniciYonetimi.PATCH("/:id/sifre-sifirla", kullaniciHandler.AdminSifreSifirla)
	}

	router.Run(":8080")
}
