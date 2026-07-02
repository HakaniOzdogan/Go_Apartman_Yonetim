package repository

import (
	"apartman-yonetim/internal/models"

	"gorm.io/gorm"
)

type DaireRepository struct {
	db *gorm.DB
}

func NewDaireRepository(db *gorm.DB) *DaireRepository {
	return &DaireRepository{db: db}
}

func (r *DaireRepository) FindAll() ([]models.Daire, error) {
	var daireler []models.Daire
	if err := r.db.Find(&daireler).Error; err != nil {
		return nil, err
	}
	return daireler, nil
}
