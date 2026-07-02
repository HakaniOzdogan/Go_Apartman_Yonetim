package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"apartman-yonetim/internal/middleware"
	"apartman-yonetim/internal/repository"
	"apartman-yonetim/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type AidatHandler struct {
	service *services.AidatService
}

func NewAidatHandler(service *services.AidatService) *AidatHandler {
	return &AidatHandler{service: service}
}

func parseUintQuery(c *gin.Context, key string) *uint {
	val := c.Query(key)
	if val == "" {
		return nil
	}
	parsed, err := strconv.ParseUint(val, 10, 64)
	if err != nil {
		return nil
	}
	result := uint(parsed)
	return &result
}

func parseIntQuery(c *gin.Context, key string) *int {
	val := c.Query(key)
	if val == "" {
		return nil
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return nil
	}
	return &parsed
}

func parseBoolQuery(c *gin.Context, key string) *bool {
	val := c.Query(key)
	if val == "" {
		return nil
	}
	parsed, err := strconv.ParseBool(val)
	if err != nil {
		return nil
	}
	return &parsed
}

func (h *AidatHandler) ListAidatlar(c *gin.Context) {
	kullaniciIDVal, _ := c.Get(middleware.ContextKullaniciID)
	kullaniciID, _ := kullaniciIDVal.(uint)

	roleVal, _ := c.Get(middleware.ContextRole)
	role, _ := roleVal.(string)

	filter := repository.AidatFilter{
		DonemAy:  parseIntQuery(c, "donemAy"),
		DonemYil: parseIntQuery(c, "donemYil"),
		OdendiMi: parseBoolQuery(c, "odendiMi"),
	}

	// daireId filtresi sadece yonetici icin gecerli; sakin icin bu alan
	// servis katmaninda kullanicinin kendi dairesiyle zorla degistiriliyor.
	if role == "yonetici" {
		filter.DaireID = parseUintQuery(c, "daireId")
	}

	aidatlar, err := h.service.GetAidatlarForUser(kullaniciID, role, filter)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "aidatlar getirilemedi")
		return
	}

	c.JSON(http.StatusOK, aidatlar)
}

type aidatCreateRequest struct {
	DaireID  uint   `json:"daireId" binding:"required"`
	DonemAy  int    `json:"donemAy" binding:"required,min=1,max=12"`
	DonemYil int    `json:"donemYil" binding:"required"`
	Tutar    string `json:"tutar" binding:"required"`
}

func (h *AidatHandler) CreateAidat(c *gin.Context) {
	var req aidatCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz istek govdesi")
		return
	}

	tutar, err := decimal.NewFromString(req.Tutar)
	if err != nil {
		respondError(c, http.StatusBadRequest, "tutar gecerli bir sayi olmali")
		return
	}

	aidat, err := h.service.CreateAidat(req.DaireID, req.DonemAy, req.DonemYil, tutar)
	if err != nil {
		if errors.Is(err, services.ErrAidatZatenVar) {
			respondError(c, http.StatusConflict, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "aidat olusturulamadi")
		return
	}

	c.JSON(http.StatusCreated, aidat)
}

type aidatTopluCreateRequest struct {
	DonemAy  int    `json:"donemAy" binding:"required,min=1,max=12"`
	DonemYil int    `json:"donemYil" binding:"required"`
	Tutar    string `json:"tutar" binding:"required"`
}

func (h *AidatHandler) CreateAidatToplu(c *gin.Context) {
	var req aidatTopluCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz istek govdesi")
		return
	}

	tutar, err := decimal.NewFromString(req.Tutar)
	if err != nil {
		respondError(c, http.StatusBadRequest, "tutar gecerli bir sayi olmali")
		return
	}

	aidatlar, err := h.service.CreateAidatTopluTumDaireler(req.DonemAy, req.DonemYil, tutar)
	if err != nil {
		if errors.Is(err, services.ErrAidatZatenVar) {
			respondError(c, http.StatusConflict, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "aidatlar olusturulamadi")
		return
	}

	c.JSON(http.StatusCreated, aidatlar)
}

type aidatOdemeRequest struct {
	OdendiMi bool `json:"odendiMi"`
}

func (h *AidatHandler) UpdateOdemeDurumu(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz id")
		return
	}

	var req aidatOdemeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz istek govdesi")
		return
	}

	aidat, err := h.service.SetOdemeDurumu(uint(id), req.OdendiMi)
	if err != nil {
		if errors.Is(err, services.ErrAidatBulunamadi) {
			respondError(c, http.StatusNotFound, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "odeme durumu guncellenemedi")
		return
	}

	c.JSON(http.StatusOK, aidat)
}

func (h *AidatHandler) DeleteAidat(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz id")
		return
	}

	if err := h.service.DeleteAidat(uint(id)); err != nil {
		if errors.Is(err, services.ErrAidatBulunamadi) {
			respondError(c, http.StatusNotFound, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "aidat silinemedi")
		return
	}

	c.Status(http.StatusNoContent)
}
