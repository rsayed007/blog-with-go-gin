package model

import (
	"time"

	"gorm.io/gorm"
)

// Post gorm.Model definition
type Post struct {
	ID        uint `gorm:"primaryKey"`
	Title     string
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
