package model

import (
	"gorm.io/gorm"
)

type Order struct {
	gorm.Model

	UserID uint `gorm:"not null"`
	User   User `gorm:"foreignKey:UserID"`

	AddressID uint     `gorm:"not null"`
	Address   *Address `gorm:"foreignKey:AddressID"`

	Status string `gorm:"size:32;not null"`

	Total float64 `gorm:"not null"`

	Items []*OrderItem `gorm:"foreignKey:OrderID"`
}
