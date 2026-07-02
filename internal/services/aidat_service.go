package services

import (
	"errors"
	"time"

	"apartman-yonetim/internal/models"
	"apartman-yonetim/internal/repository"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

var (
	ErrAidatBulunamadi = errors.New("aidat bulunamadi")
	ErrAidatZatenVar   = errors.New("bu daire icin bu donemde zaten bir aidat kaydi var")
)

const postgresUniqueViolationCode = "23505"

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == postgresUniqueViolationCode
	}
	return false
}

type AidatService struct {
	repo          *repository.AidatRepository
	daireRepo     *repository.DaireRepository
	kullaniciRepo *repository.KullaniciRepository
}

func NewAidatService(repo *repository.AidatRepository, daireRepo *repository.DaireRepository, kullaniciRepo *repository.KullaniciRepository) *AidatService {
	return &AidatService{repo: repo, daireRepo: daireRepo, kullaniciRepo: kullaniciRepo}
}

// GetAidatlarForUser rol bazli gorunurluk kuralini uygular: sakin sadece kendi
// dairesinin aidatlarini gorur, yonetici filtreye gore hepsini gorebilir.
func (s *AidatService) GetAidatlarForUser(kullaniciID uint, role string, filter repository.AidatFilter) ([]models.Aidat, error) {
	if role == string(models.RolSakin) {
		kullanici, err := s.kullaniciRepo.FindByID(kullaniciID)
		if err != nil {
			return nil, err
		}
		if kullanici.DaireID == nil {
			return []models.Aidat{}, nil
		}
		filter.DaireID = kullanici.DaireID
	}

	return s.repo.FindAll(filter)
}

func (s *AidatService) GetAidatByID(id uint) (*models.Aidat, error) {
	aidat, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAidatBulunamadi
		}
		return nil, err
	}
	return aidat, nil
}

func (s *AidatService) CreateAidat(daireID uint, donemAy, donemYil int, tutar decimal.Decimal) (*models.Aidat, error) {
	aidat := &models.Aidat{
		DaireID:  daireID,
		DonemAy:  donemAy,
		DonemYil: donemYil,
		Tutar:    tutar,
	}

	if err := s.repo.Create(aidat); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrAidatZatenVar
		}
		return nil, err
	}
	return aidat, nil
}

// CreateAidatTopluTumDaireler tum dairelere ayni donem/tutar icin aidat olusturur.
func (s *AidatService) CreateAidatTopluTumDaireler(donemAy, donemYil int, tutar decimal.Decimal) ([]models.Aidat, error) {
	daireler, err := s.daireRepo.FindAll()
	if err != nil {
		return nil, err
	}

	aidatlar := make([]models.Aidat, 0, len(daireler))
	for _, daire := range daireler {
		aidatlar = append(aidatlar, models.Aidat{
			DaireID:  daire.ID,
			DonemAy:  donemAy,
			DonemYil: donemYil,
			Tutar:    tutar,
		})
	}

	if err := s.repo.CreateBulk(aidatlar); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrAidatZatenVar
		}
		return nil, err
	}
	return aidatlar, nil
}

func (s *AidatService) SetOdemeDurumu(id uint, odendiMi bool) (*models.Aidat, error) {
	aidat, err := s.GetAidatByID(id)
	if err != nil {
		return nil, err
	}

	aidat.OdendiMi = odendiMi
	if odendiMi {
		simdi := time.Now()
		aidat.OdemeTarihi = &simdi
	} else {
		aidat.OdemeTarihi = nil
	}

	if err := s.repo.Update(aidat); err != nil {
		return nil, err
	}
	return aidat, nil
}

func (s *AidatService) DeleteAidat(id uint) error {
	if _, err := s.GetAidatByID(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}
