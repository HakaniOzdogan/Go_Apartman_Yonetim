package repository

import (
	"apartman-yonetim/internal/models"

	"gorm.io/gorm"
)

type DuyuruRepository struct {
	db *gorm.DB
}

func NewDuyuruRepository(db *gorm.DB) *DuyuruRepository {
	return &DuyuruRepository{db: db}
}

func (r *DuyuruRepository) FindAll() ([]models.Duyuru, error) {
	var duyurular []models.Duyuru
	if err := r.db.Preload("OlusturanKullanici").Order("created_at desc").Find(&duyurular).Error; err != nil {
		return nil, err
	}
	return duyurular, nil
}

func (r *DuyuruRepository) FindByID(id uint) (*models.Duyuru, error) {
	var duyuru models.Duyuru
	if err := r.db.Preload("OlusturanKullanici").First(&duyuru, id).Error; err != nil {
		return nil, err
	}
	return &duyuru, nil
}

func (r *DuyuruRepository) Create(duyuru *models.Duyuru) error {
	return r.db.Create(duyuru).Error
}

func (r *DuyuruRepository) Delete(id uint) error {
	return r.db.Delete(&models.Duyuru{}, id).Error
}
