package handlers

import (
	"errors"
	"net/http"

	"apartman-yonetim/internal/middleware"
	"apartman-yonetim/internal/services"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *services.AuthService
}

func NewAuthHandler(service *services.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "kullanici adi ve sifre zorunlu")
		return
	}

	token, err := h.service.Login(req.Username, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrGecersizGiris) {
			respondError(c, http.StatusUnauthorized, err.Error())
			return
		}
		respondError(c, http.StatusInternalServerError, "giris yapilamadi")
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (h *AuthHandler) Me(c *gin.Context) {
	kullaniciID, _ := c.Get(middleware.ContextKullaniciID)
	role, _ := c.Get(middleware.ContextRole)

	c.JSON(http.StatusOK, gin.H{
		"kullaniciId": kullaniciID,
		"role":        role,
	})
}
