package repository

import (
	"apartman-yonetim/internal/models"

	"gorm.io/gorm"
)

type TalepRepository struct {
	db *gorm.DB
}

func NewTalepRepository(db *gorm.DB) *TalepRepository {
	return &TalepRepository{db: db}
}

func (r *TalepRepository) FindAll() ([]models.Talep, error) {
	var talepler []models.Talep
	if err := r.db.Preload("OlusturanKullanici").Order("created_at desc").Find(&talepler).Error; err != nil {
		return nil, err
	}
	return talepler, nil
}

func (r *TalepRepository) FindByID(id uint) (*models.Talep, error) {
	var talep models.Talep
	if err := r.db.
		Preload("OlusturanKullanici").
		Preload("Yorumlar.Kullanici").
		First(&talep, id).Error; err != nil {
		return nil, err
	}
	return &talep, nil
}

func (r *TalepRepository) Create(talep *models.Talep) error {
	return r.db.Create(talep).Error
}

func (r *TalepRepository) Update(talep *models.Talep) error {
	return r.db.Save(talep).Error
}
