package model

import "gorm.io/gorm"

type User struct {
	gorm.Model

	Firstname    string `gorm:"size:64;not null"`
	Lastname     string `gorm:"size:64;not null"`
	Email        string `gorm:"size:128;not null;unique"`
	Phone        string `gorm:"size:13;not nul;unique"`
	PasswordHash string `gorm:"size:255;not null"`

	Role string `gorm:"size:16;not null"`

	Orders []Order
}
