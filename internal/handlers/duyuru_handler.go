package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"apartman-yonetim/internal/services"

	"github.com/gin-gonic/gin"
)

type DuyuruHandler struct {
	service *services.DuyuruService
}

func NewDuyuruHandler(service *services.DuyuruService) *DuyuruHandler {
	return &DuyuruHandler{service: service}
}

func (h *DuyuruHandler) ListDuyurular(c *gin.Context) {
	duyurular, err := h.service.GetDuyurular()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "duyurular getirilemedi")
		return
	}

	c.JSON(http.StatusOK, duyurular)
}

type duyuruCreateRequest struct {
	Baslik string `json:"baslik" binding:"required,max=200"`
	Icerik string `json:"icerik" binding:"required"`
}

func (h *DuyuruHandler) CreateDuyuru(c *gin.Context) {
	var req duyuruCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz istek govdesi")
		return
	}

	duyuru, err := h.service.CreateDuyuru(currentKullaniciID(c), req.Baslik, req.Icerik)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "duyuru olusturulamadi")
		return
	}

	c.JSON(http.StatusCreated, duyuru)
}

func (h *DuyuruHandler) DeleteDuyuru(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz id")
		return
	}

	if err := h.service.DeleteDuyuru(uint(id)); err != nil {
		if errors.Is(err, services.ErrDuyuruBulunamadi) {
			respondError(c, http.StatusNotFound, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "duyuru silinemedi")
		return
	}

	c.Status(http.StatusNoContent)
}
