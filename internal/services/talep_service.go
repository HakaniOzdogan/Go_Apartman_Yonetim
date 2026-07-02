package services

import (
	"errors"

	"apartman-yonetim/internal/models"
	"apartman-yonetim/internal/repository"

	"gorm.io/gorm"
)

var (
	ErrTalepBulunamadi   = errors.New("talep bulunamadi")
	ErrKullaniciDaireYok = errors.New("bu kullaniciya bagli bir daire yok, talep olusturulamiyor")
)

type TalepService struct {
	repo          *repository.TalepRepository
	yorumRepo     *repository.TalepYorumuRepository
	kullaniciRepo *repository.KullaniciRepository
}

func NewTalepService(repo *repository.TalepRepository, yorumRepo *repository.TalepYorumuRepository, kullaniciRepo *repository.KullaniciRepository) *TalepService {
	return &TalepService{repo: repo, yorumRepo: yorumRepo, kullaniciRepo: kullaniciRepo}
}

// gizleGerekiyorsaTemizle, isim_gizli=true olan ve admin olmayan bir goruntuleyici
// icin talebi olusturan kisinin kimlik bilgilerini response'tan cikarir.
func gizleGerekiyorsaTemizle(talep *models.Talep, viewerRole string) {
	if talep.IsimGizli && viewerRole != string(models.RolYonetici) {
		talep.OlusturanKullaniciID = 0
		talep.OlusturanKullanici = nil
	}
}

func (s *TalepService) GetTalepler(viewerRole string) ([]models.Talep, error) {
	talepler, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	for i := range talepler {
		gizleGerekiyorsaTemizle(&talepler[i], viewerRole)
	}

	return talepler, nil
}

func (s *TalepService) GetTalepByID(id uint, viewerRole string) (*models.Talep, error) {
	talep, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTalepBulunamadi
		}
		return nil, err
	}

	gizleGerekiyorsaTemizle(talep, viewerRole)

	return talep, nil
}

func (s *TalepService) CreateTalep(kullaniciID uint, baslik, aciklama string, isimGizli bool) (*models.Talep, error) {
	kullanici, err := s.kullaniciRepo.FindByID(kullaniciID)
	if err != nil {
		return nil, err
	}
	if kullanici.DaireID == nil {
		return nil, ErrKullaniciDaireYok
	}

	talep := &models.Talep{
		DaireID:              *kullanici.DaireID,
		OlusturanKullaniciID: kullaniciID,
		Baslik:               baslik,
		Aciklama:             aciklama,
		Durum:                models.TalepDurumAcik,
		IsimGizli:            isimGizli,
	}

	if err := s.repo.Create(talep); err != nil {
		return nil, err
	}
	return talep, nil
}

func (s *TalepService) UpdateDurum(id uint, durum models.TalepDurum) (*models.Talep, error) {
	talep, err := s.GetTalepByID(id, string(models.RolYonetici))
	if err != nil {
		return nil, err
	}

	talep.Durum = durum
	if err := s.repo.Update(talep); err != nil {
		return nil, err
	}
	return talep, nil
}

func (s *TalepService) CreateYorum(talepID, kullaniciID uint, yorum string) (*models.TalepYorumu, error) {
	if _, err := s.GetTalepByID(talepID, string(models.RolYonetici)); err != nil {
		return nil, err
	}

	talepYorumu := &models.TalepYorumu{
		TalepID:     talepID,
		KullaniciID: kullaniciID,
		Yorum:       yorum,
	}

	if err := s.yorumRepo.Create(talepYorumu); err != nil {
		return nil, err
	}
	return talepYorumu, nil
}
