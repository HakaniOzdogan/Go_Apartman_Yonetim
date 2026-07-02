package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"apartman-yonetim/internal/middleware"
	"apartman-yonetim/internal/models"
	"apartman-yonetim/internal/services"

	"github.com/gin-gonic/gin"
)

type TalepHandler struct {
	service *services.TalepService
}

func NewTalepHandler(service *services.TalepService) *TalepHandler {
	return &TalepHandler{service: service}
}

func currentRole(c *gin.Context) string {
	roleVal, _ := c.Get(middleware.ContextRole)
	role, _ := roleVal.(string)
	return role
}

func currentKullaniciID(c *gin.Context) uint {
	idVal, _ := c.Get(middleware.ContextKullaniciID)
	id, _ := idVal.(uint)
	return id
}

func (h *TalepHandler) ListTalepler(c *gin.Context) {
	talepler, err := h.service.GetTalepler(currentRole(c))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "talepler getirilemedi")
		return
	}

	c.JSON(http.StatusOK, talepler)
}

func (h *TalepHandler) GetTalep(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz id")
		return
	}

	talep, err := h.service.GetTalepByID(uint(id), currentRole(c))
	if err != nil {
		if errors.Is(err, services.ErrTalepBulunamadi) {
			respondError(c, http.StatusNotFound, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "talep getirilemedi")
		return
	}

	c.JSON(http.StatusOK, talep)
}

type talepCreateRequest struct {
	Baslik    string `json:"baslik" binding:"required,max=200"`
	Aciklama  string `json:"aciklama" binding:"required"`
	IsimGizli bool   `json:"isimGizli"`
}

func (h *TalepHandler) CreateTalep(c *gin.Context) {
	var req talepCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz istek govdesi")
		return
	}

	talep, err := h.service.CreateTalep(currentKullaniciID(c), req.Baslik, req.Aciklama, req.IsimGizli)
	if err != nil {
		if errors.Is(err, services.ErrKullaniciDaireYok) {
			respondError(c, http.StatusBadRequest, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "talep olusturulamadi")
		return
	}

	c.JSON(http.StatusCreated, talep)
}

type talepDurumRequest struct {
	Durum string `json:"durum" binding:"required,oneof=acik islemde kapali"`
}

func (h *TalepHandler) UpdateDurum(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz id")
		return
	}

	var req talepDurumRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "durum acik, islemde veya kapali olmali")
		return
	}

	talep, err := h.service.UpdateDurum(uint(id), models.TalepDurum(req.Durum))
	if err != nil {
		if errors.Is(err, services.ErrTalepBulunamadi) {
			respondError(c, http.StatusNotFound, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "talep guncellenemedi")
		return
	}

	c.JSON(http.StatusOK, talep)
}

type yorumCreateRequest struct {
	Yorum string `json:"yorum" binding:"required"`
}

func (h *TalepHandler) CreateYorum(c *gin.Context) {
	talepID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz id")
		return
	}

	var req yorumCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "yorum metni zorunlu")
		return
	}

	yorum, err := h.service.CreateYorum(uint(talepID), currentKullaniciID(c), req.Yorum)
	if err != nil {
		if errors.Is(err, services.ErrTalepBulunamadi) {
			respondError(c, http.StatusNotFound, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "yorum eklenemedi")
		return
	}

	c.JSON(http.StatusCreated, yorum)
}
