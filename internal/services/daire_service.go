package services

import (
	"errors"

	"apartman-yonetim/internal/models"
	"apartman-yonetim/internal/repository"

	"gorm.io/gorm"
)

var ErrDaireBulunamadi = errors.New("daire bulunamadi")

type DaireService struct {
	repo *repository.DaireRepository
}

func NewDaireService(repo *repository.DaireRepository) *DaireService {
	return &DaireService{repo: repo}
}

func (s *DaireService) GetAllDaireler() ([]models.Daire, error) {
	return s.repo.FindAll()
}

func (s *DaireService) GetDaireByID(id uint) (*models.Daire, error) {
	daire, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDaireBulunamadi
		}
		return nil, err
	}
	return daire, nil
}

func (s *DaireService) CreateDaire(daireNo string, kat int, metrekare *int) (*models.Daire, error) {
	daire := &models.Daire{
		DaireNo:   daireNo,
		Kat:       kat,
		Metrekare: metrekare,
	}

	if err := s.repo.Create(daire); err != nil {
		return nil, err
	}
	return daire, nil
}

func (s *DaireService) UpdateDaire(id uint, daireNo *string, kat *int, metrekare *int) (*models.Daire, error) {
	daire, err := s.GetDaireByID(id)
	if err != nil {
		return nil, err
	}

	if daireNo != nil {
		daire.DaireNo = *daireNo
	}
	if kat != nil {
		daire.Kat = *kat
	}
	if metrekare != nil {
		daire.Metrekare = metrekare
	}

	if err := s.repo.Update(daire); err != nil {
		return nil, err
	}
	return daire, nil
}

func (s *DaireService) DeleteDaire(id uint) error {
	if _, err := s.GetDaireByID(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}
