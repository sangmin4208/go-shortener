package main

import (
	"github.com/gin-gonic/gin"
	// 경로 변경
	"github.com/sangmin4208/go-shortener/internal/handlers"
	"github.com/sangmin4208/go-shortener/internal/storage"
)

func main() {
	// database -> storage
	storage.InitDB()

	r := gin.Default()

	r.POST("/shorten", handlers.ShortenURL)
	r.GET("/:shortID", handlers.RedirectURL)
	r.GET("/stats/:shortID", handlers.GetStats)

	r.Run(":8080")
}
