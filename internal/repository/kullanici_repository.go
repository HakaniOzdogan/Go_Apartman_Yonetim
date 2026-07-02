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

func (r *KullaniciRepository) FindByID(id uint) (*models.Kullanici, error) {
	var kullanici models.Kullanici
	if err := r.db.First(&kullanici, id).Error; err != nil {
		return nil, err
	}
	return &kullanici, nil
}

func (r *KullaniciRepository) FindAll() ([]models.Kullanici, error) {
	var kullanicilar []models.Kullanici
	if err := r.db.Preload("Daire").Find(&kullanicilar).Error; err != nil {
		return nil, err
	}
	return kullanicilar, nil
}

func (r *KullaniciRepository) Create(kullanici *models.Kullanici) error {
	return r.db.Create(kullanici).Error
}

func (r *KullaniciRepository) Update(kullanici *models.Kullanici) error {
	return r.db.Save(kullanici).Error
}

func (r *KullaniciRepository) Delete(id uint) error {
	return r.db.Delete(&models.Kullanici{}, id).Error
}
