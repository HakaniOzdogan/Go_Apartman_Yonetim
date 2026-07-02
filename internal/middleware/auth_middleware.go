package middleware

import (
	"net/http"
	"strings"

	"apartman-yonetim/internal/auth"

	"github.com/gin-gonic/gin"
)

const (
	ContextKullaniciID = "kullaniciId"
	ContextRole        = "role"
)

func AuthRequired(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		const prefix = "Bearer "

		if !strings.HasPrefix(header, prefix) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "yetkilendirme basligi eksik"})
			return
		}

		tokenString := strings.TrimPrefix(header, prefix)

		claims, err := auth.ParseToken(jwtSecret, tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token gecersiz veya suresi dolmus"})
			return
		}

		c.Set(ContextKullaniciID, claims.KullaniciID)
		c.Set(ContextRole, claims.Role)

		c.Next()
	}
}
