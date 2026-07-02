package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"apartman-yonetim/internal/models"
	"apartman-yonetim/internal/services"

	"github.com/gin-gonic/gin"
)

type KullaniciHandler struct {
	service *services.KullaniciService
}

func NewKullaniciHandler(service *services.KullaniciService) *KullaniciHandler {
	return &KullaniciHandler{service: service}
}

func (h *KullaniciHandler) ListKullanicilar(c *gin.Context) {
	kullanicilar, err := h.service.GetKullanicilar()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "kullanicilar getirilemedi")
		return
	}
	c.JSON(http.StatusOK, kullanicilar)
}

type kullaniciCreateRequest struct {
	AdSoyad  string `json:"adSoyad" binding:"required"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role" binding:"required,oneof=yonetici sakin"`
	DaireID  *uint  `json:"daireId"`
}

func (h *KullaniciHandler) CreateKullanici(c *gin.Context) {
	var req kullaniciCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz istek govdesi")
		return
	}

	kullanici, err := h.service.CreateKullanici(req.AdSoyad, req.Username, req.Password, models.Rol(req.Role), req.DaireID)
	if err != nil {
		if errors.Is(err, services.ErrKullaniciAdiZatenVar) {
			respondError(c, http.StatusConflict, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "kullanici olusturulamadi")
		return
	}

	c.JSON(http.StatusCreated, kullanici)
}

type kullaniciUpdateRequest struct {
	AdSoyad string `json:"adSoyad" binding:"required"`
	Role    string `json:"role" binding:"required,oneof=yonetici sakin"`
	DaireID *uint  `json:"daireId"`
}

func (h *KullaniciHandler) UpdateKullanici(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz id")
		return
	}

	var req kullaniciUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz istek govdesi")
		return
	}

	kullanici, err := h.service.UpdateKullanici(uint(id), req.AdSoyad, models.Rol(req.Role), req.DaireID)
	if err != nil {
		if errors.Is(err, services.ErrKullaniciBulunamadi) {
			respondError(c, http.StatusNotFound, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "kullanici guncellenemedi")
		return
	}

	c.JSON(http.StatusOK, kullanici)
}

func (h *KullaniciHandler) DeleteKullanici(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz id")
		return
	}

	if err := h.service.DeleteKullanici(uint(id)); err != nil {
		if errors.Is(err, services.ErrKullaniciBulunamadi) {
			respondError(c, http.StatusNotFound, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "kullanici silinemedi")
		return
	}

	c.Status(http.StatusNoContent)
}

type sifreSifirlaRequest struct {
	YeniSifre string `json:"yeniSifre" binding:"required,min=6"`
}

func (h *KullaniciHandler) AdminSifreSifirla(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz id")
		return
	}

	var req sifreSifirlaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "yeni sifre en az 6 karakter olmali")
		return
	}

	if err := h.service.AdminSifreSifirla(uint(id), req.YeniSifre); err != nil {
		if errors.Is(err, services.ErrKullaniciBulunamadi) {
			respondError(c, http.StatusNotFound, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "sifre sifirlanamadi")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "sifre sifirlandi"})
}

type sifreDegistirRequest struct {
	EskiSifre string `json:"eskiSifre" binding:"required"`
	YeniSifre string `json:"yeniSifre" binding:"required,min=6"`
}

func (h *KullaniciHandler) SifreDegistir(c *gin.Context) {
	kullaniciID := currentKullaniciID(c)

	var req sifreDegistirRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz istek govdesi")
		return
	}

	if err := h.service.SifreDegistir(kullaniciID, req.EskiSifre, req.YeniSifre); err != nil {
		if errors.Is(err, services.ErrEskiSifreYanlis) {
			respondError(c, http.StatusUnauthorized, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "sifre degistirilemedi")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "sifre degistirildi"})
}
