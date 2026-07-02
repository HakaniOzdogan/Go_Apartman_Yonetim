package database

import (
	"log"

	"apartman-yonetim/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg config.Config) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("veritabanina baglanilamadi: %v", err)
	}

	return db
}
