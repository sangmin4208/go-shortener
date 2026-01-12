package main

import (
	"fmt"
	"math/rand"
	"net/http"

	"github.com/gin-gonic/gin"
)

var urlStore = make(map[string]string)

type ShortenReq struct {
	URL string `json:"url" binding:"required"`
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
		urlStore[shortID] = req.URL

		shortURL := "http://localhost:8080/" + shortID
		c.JSON(http.StatusOK, gin.H{
			"short_url":    shortURL,
			"original_url": req.URL,
		})
	})

	// [GET] 리다이렉트
	r.GET("/:shortID", func(c *gin.Context) {
		shortID := c.Param("shortID")
		fmt.Println("shortID", shortID)
		if originalURL, exists := urlStore[shortID]; exists {
			fmt.Println("originalURL", originalURL)
			fmt.Println("exists", exists)
			c.Redirect(http.StatusFound, originalURL)
		} else {
			c.JSON(http.StatusNotFound, gin.H{"error": "존재하지 않는 URL입니다"})
		}
	})

	r.Run(":8080")
}
