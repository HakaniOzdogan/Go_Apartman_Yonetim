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

func (r *DaireRepository) FindByID(id uint) (*models.Daire, error) {
	var daire models.Daire
	if err := r.db.First(&daire, id).Error; err != nil {
		return nil, err
	}
	return &daire, nil
}

func (r *DaireRepository) Create(daire *models.Daire) error {
	return r.db.Create(daire).Error
}

func (r *DaireRepository) Update(daire *models.Daire) error {
	return r.db.Save(daire).Error
}

func (r *DaireRepository) Delete(id uint) error {
	return r.db.Delete(&models.Daire{}, id).Error
}
