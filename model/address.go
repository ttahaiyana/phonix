package model

import (
	"gorm.io/gorm"
)

type Address struct {
	gorm.Model

	UserID uint `gorm:"not null"`

	City      string `gorm:"size:64;not null"`
	Street    string `gorm:"size:128;not null"`
	House     string `gorm:"size:32;not null"`
	Apartment string `gorm:"size:32"`
	IsDefault bool   `gorm:"default:false"`
}
