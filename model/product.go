package model

import "gorm.io/gorm"

type Product struct {
	gorm.Model

	Name       string  `gorm:"size:128;not null"`
	Brand      string  `gorm:"size:64;not null"`
	Price      float64 `gorm:"not null"`
	Stock      uint    `gorm:"not null"`
	Color      string  `gorm:"size:32"`
	Storage    string  `gorm:"size:32"`
	ScreenSize float64 `gorm:"not null"`

	ImageURL string `gorm:"size:255"`

	Description string `gorm:"type:text"`
}
