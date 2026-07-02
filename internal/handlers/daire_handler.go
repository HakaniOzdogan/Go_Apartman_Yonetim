package handlers

import (
	"net/http"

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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "daireler getirilemedi"})
		return
	}

	c.JSON(http.StatusOK, daireler)
}
