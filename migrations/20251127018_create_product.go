package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/ttahaiyana/phonix/model"
	"gorm.io/gorm"
)

var M20251127018CreateProduct = gormigrate.Migration{
	ID: "20251127018_create_product",
	Migrate: func(tx *gorm.DB) error {
		return tx.AutoMigrate(&model.Product{})
	},
	Rollback: func(tx *gorm.DB) error {
		return tx.AutoMigrate(&model.Product{})
	},
}
