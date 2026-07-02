package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"apartman-yonetim/internal/services"

	"github.com/gin-gonic/gin"
)

type DaireHandler struct {
	service *services.DaireService
}

func NewDaireHandler(service *services.DaireService) *DaireHandler {
	return &DaireHandler{service: service}
}

func (h *DaireHandler) ListDaireler(c *gin.Context) {
	daireler, err := h.service.GetAllDaireler()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "daireler getirilemedi")
		return
	}

	c.JSON(http.StatusOK, daireler)
}

func (h *DaireHandler) GetDaire(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz id")
		return
	}

	daire, err := h.service.GetDaireByID(uint(id))
	if err != nil {
		if errors.Is(err, services.ErrDaireBulunamadi) {
			respondError(c, http.StatusNotFound, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "daire getirilemedi")
		return
	}

	c.JSON(http.StatusOK, daire)
}

type daireCreateRequest struct {
	DaireNo   string `json:"daireNo" binding:"required,max=10"`
	Kat       *int   `json:"kat" binding:"required"`
	Metrekare *int   `json:"metrekare" binding:"omitempty,min=1"`
}

func (h *DaireHandler) CreateDaire(c *gin.Context) {
	var req daireCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz istek: daireNo ve kat zorunlu")
		return
	}

	daire, err := h.service.CreateDaire(req.DaireNo, *req.Kat, req.Metrekare)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "daire olusturulamadi")
		return
	}

	c.JSON(http.StatusCreated, daire)
}

type daireUpdateRequest struct {
	DaireNo   *string `json:"daireNo" binding:"omitempty,max=10"`
	Kat       *int    `json:"kat"`
	Metrekare *int    `json:"metrekare" binding:"omitempty,min=1"`
}

func (h *DaireHandler) UpdateDaire(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz id")
		return
	}

	var req daireUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz istek govdesi")
		return
	}

	daire, err := h.service.UpdateDaire(uint(id), req.DaireNo, req.Kat, req.Metrekare)
	if err != nil {
		if errors.Is(err, services.ErrDaireBulunamadi) {
			respondError(c, http.StatusNotFound, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "daire guncellenemedi")
		return
	}

	c.JSON(http.StatusOK, daire)
}

func (h *DaireHandler) DeleteDaire(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "gecersiz id")
		return
	}

	if err := h.service.DeleteDaire(uint(id)); err != nil {
		if errors.Is(err, services.ErrDaireBulunamadi) {
			respondError(c, http.StatusNotFound, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "daire silinemedi")
		return
	}

	c.Status(http.StatusNoContent)
}
