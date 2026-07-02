package services

import (
	"errors"

	"apartman-yonetim/internal/auth"
	"apartman-yonetim/internal/repository"
)

var ErrGecersizGiris = errors.New("kullanici adi veya sifre hatali")

type AuthService struct {
	kullaniciRepo *repository.KullaniciRepository
	jwtSecret     string
}

func NewAuthService(kullaniciRepo *repository.KullaniciRepository, jwtSecret string) *AuthService {
	return &AuthService{kullaniciRepo: kullaniciRepo, jwtSecret: jwtSecret}
}

func (s *AuthService) Login(username, password string) (string, error) {
	kullanici, err := s.kullaniciRepo.FindByUsername(username)
	if err != nil {
		return "", ErrGecersizGiris
	}

	if err := auth.CheckPassword(kullanici.PasswordHash, password); err != nil {
		return "", ErrGecersizGiris
	}

	return auth.GenerateToken(s.jwtSecret, kullanici.ID, string(kullanici.Role))
}
