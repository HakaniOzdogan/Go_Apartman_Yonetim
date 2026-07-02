package repository

import (
	"apartman-yonetim/internal/models"

	"gorm.io/gorm"
)

type AidatFilter struct {
	DaireID  *uint
	DonemAy  *int
	DonemYil *int
	OdendiMi *bool
}

type AidatRepository struct {
	db *gorm.DB
}

func NewAidatRepository(db *gorm.DB) *AidatRepository {
	return &AidatRepository{db: db}
}

func (r *AidatRepository) FindAll(filter AidatFilter) ([]models.Aidat, error) {
	query := r.db.Model(&models.Aidat{}).Preload("Daire")

	if filter.DaireID != nil {
		query = query.Where("daire_id = ?", *filter.DaireID)
	}
	if filter.DonemAy != nil {
		query = query.Where("donem_ay = ?", *filter.DonemAy)
	}
	if filter.DonemYil != nil {
		query = query.Where("donem_yil = ?", *filter.DonemYil)
	}
	if filter.OdendiMi != nil {
		query = query.Where("odendi_mi = ?", *filter.OdendiMi)
	}

	var aidatlar []models.Aidat
	if err := query.Find(&aidatlar).Error; err != nil {
		return nil, err
	}
	return aidatlar, nil
}

func (r *AidatRepository) FindByID(id uint) (*models.Aidat, error) {
	var aidat models.Aidat
	if err := r.db.First(&aidat, id).Error; err != nil {
		return nil, err
	}
	return &aidat, nil
}

func (r *AidatRepository) Create(aidat *models.Aidat) error {
	return r.db.Create(aidat).Error
}

func (r *AidatRepository) CreateBulk(aidatlar []models.Aidat) error {
	return r.db.Create(&aidatlar).Error
}

func (r *AidatRepository) Update(aidat *models.Aidat) error {
	return r.db.Save(aidat).Error
}

func (r *AidatRepository) Delete(id uint) error {
	return r.db.Delete(&models.Aidat{}, id).Error
}
