package repository

import (
	"apartman-yonetim/internal/models"

	"gorm.io/gorm"
)

type KullaniciRepository struct {
	db *gorm.DB
}

func NewKullaniciRepository(db *gorm.DB) *KullaniciRepository {
	return &KullaniciRepository{db: db}
}

func (r *KullaniciRepository) FindByUsername(username string) (*models.Kullanici, error) {
	var kullanici models.Kullanici
	if err := r.db.Where("username = ?", username).First(&kullanici).Error; err != nil {
		return nil, err
	}
	return &kullanici, nil
}
