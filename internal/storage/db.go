package storage // 이름 변경!

import (
	"log"

	// 경로 변경: models -> internal/models
	"github.com/sangmin4208/go-shortener/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	// (내용 동일)
	var err error
	DB, err = gorm.Open(sqlite.Open("urls.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ DB 연결 실패:", err)
	}
	DB.AutoMigrate(&models.ShortURL{})
}
