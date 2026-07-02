package repository

import (
	"apartman-yonetim/internal/models"

	"gorm.io/gorm"
)

type TalepYorumuRepository struct {
	db *gorm.DB
}

func NewTalepYorumuRepository(db *gorm.DB) *TalepYorumuRepository {
	return &TalepYorumuRepository{db: db}
}

func (r *TalepYorumuRepository) Create(yorum *models.TalepYorumu) error {
	return r.db.Create(yorum).Error
}
