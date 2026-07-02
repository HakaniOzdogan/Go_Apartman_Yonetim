package services

import (
	"errors"

	"apartman-yonetim/internal/models"
	"apartman-yonetim/internal/repository"

	"gorm.io/gorm"
)

var ErrDuyuruBulunamadi = errors.New("duyuru bulunamadi")

type DuyuruService struct {
	repo *repository.DuyuruRepository
}

func NewDuyuruService(repo *repository.DuyuruRepository) *DuyuruService {
	return &DuyuruService{repo: repo}
}

func (s *DuyuruService) GetDuyurular() ([]models.Duyuru, error) {
	return s.repo.FindAll()
}

func (s *DuyuruService) CreateDuyuru(kullaniciID uint, baslik, icerik string) (*models.Duyuru, error) {
	duyuru := &models.Duyuru{
		Baslik:               baslik,
		Icerik:               icerik,
		OlusturanKullaniciID: kullaniciID,
	}

	if err := s.repo.Create(duyuru); err != nil {
		return nil, err
	}
	return duyuru, nil
}

func (s *DuyuruService) DeleteDuyuru(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrDuyuruBulunamadi
		}
		return err
	}
	return s.repo.Delete(id)
}
