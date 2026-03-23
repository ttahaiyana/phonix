package model

import (
	"gorm.io/gorm"
)

type CartItem struct {
	gorm.Model

	UserID uint `gorm:"not null"`
	User   User `gorm:"foreignKey:UserID"`

	ProductID uint    `gorm:"not null"`
	Product   Product `gorm:"foreignKey:ProductID;Constraint:OnDelete:CASCADE;"`

	Quantity uint `gorm:"not null"`
}
