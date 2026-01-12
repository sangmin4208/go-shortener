package main

import (
	"math/rand"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type ShortURL struct {
	gorm.Model
	ShortID     string `gorm:"uniqueIndex"`
	OriginalURL string
	Hits        int
}

type ShortenReq struct {
	URL string `json:"url" binding:"required"`
}

var db *gorm.DB

func initDB() {
	var err error
	db, err = gorm.Open(sqlite.Open("shorten.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	db.AutoMigrate(&ShortURL{})
}

// 3. 랜덤 문자열 생성기 (8자리)
func generateShortID() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 8)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func main() {
	initDB()
	r := gin.Default()

	// 2. 라우팅 정의
	// [POST] URL 단축
	r.POST("/shorten", func(c *gin.Context) {
		var req ShortenReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "URL이 필요합니다"})
			return
		}

		shortID := generateShortID()
		newURL := ShortURL{
			ShortID:     shortID,
			OriginalURL: req.URL,
			Hits:        0,
		}
		if result := db.Create(&newURL); result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "URL 저장 실패"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"short_url": "http://localhost:8080/" + shortID,
		})
	})

	// [GET] 리다이렉트
	r.GET("/:shortID", func(c *gin.Context) {
		shortID := c.Param("shortID")
		var url ShortURL

		if err := db.Where("short_id = ?", shortID).First(&url).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "존재하지 않는 URL입니다"})
			return
		}

		go func() {
			db.Model(&url).Update("hits", gorm.Expr("hits + ?", 1))
		}()

		c.Redirect(http.StatusFound, url.OriginalURL)
	})

	r.GET("/stats/:shortID", func(c *gin.Context) {
		shortID := c.Param("shortID")
		var url ShortURL
		if err := db.Where("short_id = ?", shortID).First(&url).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "존재하지 않는 URL입니다"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"short_id":   url.ShortID,
			"hits":       url.Hits,
			"created_at": url.CreatedAt, // 생성 시간도 확인 가능!
		})
	})

	r.Run(":8080")
}
