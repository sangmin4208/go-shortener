package models

import "gorm.io/gorm"

type ShortURL struct {
	gorm.Model
	ShortID     string `gorm:"uniqueIndex"`
	OriginalURL string
	Hits        int
}
