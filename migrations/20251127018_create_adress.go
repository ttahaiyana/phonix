package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/ttahaiyana/phonix/model"
	"gorm.io/gorm"
)

var M20251127018CreateAdress = gormigrate.Migration{
	ID: "20251127018_create_adress",
	Migrate: func(tx *gorm.DB) error {
		return tx.AutoMigrate(&model.Address{})
	},
	Rollback: func(tx *gorm.DB) error {
		return tx.AutoMigrate(&model.Address{})
	},
}
