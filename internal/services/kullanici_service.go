package services

import (
	"errors"

	"apartman-yonetim/internal/auth"
	"apartman-yonetim/internal/models"
	"apartman-yonetim/internal/repository"

	"gorm.io/gorm"
)

var (
	ErrKullaniciBulunamadi  = errors.New("kullanici bulunamadi")
	ErrKullaniciAdiZatenVar = errors.New("bu kullanici adi zaten kullaniliyor")
	ErrEskiSifreYanlis      = errors.New("eski sifre yanlis")
)

type KullaniciService struct {
	repo *repository.KullaniciRepository
}

func NewKullaniciService(repo *repository.KullaniciRepository) *KullaniciService {
	return &KullaniciService{repo: repo}
}

func (s *KullaniciService) GetKullanicilar() ([]models.Kullanici, error) {
	return s.repo.FindAll()
}

func (s *KullaniciService) GetKullaniciByID(id uint) (*models.Kullanici, error) {
	kullanici, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrKullaniciBulunamadi
		}
		return nil, err
	}
	return kullanici, nil
}

func (s *KullaniciService) CreateKullanici(adSoyad, username, password string, role models.Rol, daireID *uint) (*models.Kullanici, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	kullanici := &models.Kullanici{
		AdSoyad:      adSoyad,
		Username:     username,
		PasswordHash: hash,
		Role:         role,
		DaireID:      daireID,
	}

	if err := s.repo.Create(kullanici); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrKullaniciAdiZatenVar
		}
		return nil, err
	}
	return kullanici, nil
}

func (s *KullaniciService) UpdateKullanici(id uint, adSoyad string, role models.Rol, daireID *uint) (*models.Kullanici, error) {
	kullanici, err := s.GetKullaniciByID(id)
	if err != nil {
		return nil, err
	}

	kullanici.AdSoyad = adSoyad
	kullanici.Role = role
	kullanici.DaireID = daireID

	if err := s.repo.Update(kullanici); err != nil {
		return nil, err
	}
	return kullanici, nil
}

func (s *KullaniciService) DeleteKullanici(id uint) error {
	if _, err := s.GetKullaniciByID(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}

// AdminSifreSifirla, adminin bir kullanicinin eski sifresini bilmeden yeni
// bir sifre atamasini saglar (unutulan sifre senaryosu icin).
func (s *KullaniciService) AdminSifreSifirla(id uint, yeniSifre string) error {
	kullanici, err := s.GetKullaniciByID(id)
	if err != nil {
		return err
	}

	hash, err := auth.HashPassword(yeniSifre)
	if err != nil {
		return err
	}

	kullanici.PasswordHash = hash
	return s.repo.Update(kullanici)
}

// SifreDegistir, kullanicinin kendi eski sifresini dogrulayarak sifresini
// degistirmesini saglar (kendi kendine servis).
func (s *KullaniciService) SifreDegistir(kullaniciID uint, eskiSifre, yeniSifre string) error {
	kullanici, err := s.GetKullaniciByID(kullaniciID)
	if err != nil {
		return err
	}

	if err := auth.CheckPassword(kullanici.PasswordHash, eskiSifre); err != nil {
		return ErrEskiSifreYanlis
	}

	hash, err := auth.HashPassword(yeniSifre)
	if err != nil {
		return err
	}

	kullanici.PasswordHash = hash
	return s.repo.Update(kullanici)
}
