package services

import (
	"apartman-yonetim/internal/models"
	"apartman-yonetim/internal/repository"
)

type DaireService struct {
	repo *repository.DaireRepository
}

func NewDaireService(repo *repository.DaireRepository) *DaireService {
	return &DaireService{repo: repo}
}

func (s *DaireService) GetAllDaireler() ([]models.Daire, error) {
	return s.repo.FindAll()
}
