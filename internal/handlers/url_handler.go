package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	// 경로 변경된 패키지들 import
	"github.com/sangmin4208/go-shortener/internal/models"
	"github.com/sangmin4208/go-shortener/internal/storage"
	"github.com/sangmin4208/go-shortener/pkg/keygen" // 유틸리티 추가
	"gorm.io/gorm"
)

// (ShortenReq 구조체 동일)
type ShortenReq struct {
	URL string `json:"url" binding:"required"`
}

func ShortenURL(c *gin.Context) {
	var req ShortenReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "URL이 필요합니다"})
		return
	}

	// pkg/keygen 사용
	shortID := keygen.GenerateShortID()

	newURL := models.ShortURL{
		ShortID:     shortID,
		OriginalURL: req.URL,
		Hits:        0,
	}

	// database -> storage로 변경
	if result := storage.DB.Create(&newURL); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB 저장 실패"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"short_url": "http://localhost:8080/" + shortID,
	})
}

func RedirectURL(c *gin.Context) {
	shortID := c.Param("shortID")
	var url models.ShortURL

	// database -> storage
	if err := storage.DB.Where("short_id = ?", shortID).First(&url).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "존재하지 않는 URL"})
		return
	}

	go func() {
		storage.DB.Model(&url).Update("hits", gorm.Expr("hits + ?", 1))
	}()

	c.Redirect(http.StatusFound, url.OriginalURL)
}

func GetStats(c *gin.Context) {
	shortID := c.Param("shortID")
	var url models.ShortURL

	if err := storage.DB.Where("short_id = ?", shortID).First(&url).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "없음"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"short_id":   url.ShortID,
		"hits":       url.Hits,
		"created_at": url.CreatedAt,
	})
}
