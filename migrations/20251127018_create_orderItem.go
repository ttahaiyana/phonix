package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/ttahaiyana/phonix/model"
	"gorm.io/gorm"
)

var M20251127018CreateOrderItem = gormigrate.Migration{
	ID: "20251127018_create_order_item",
	Migrate: func(tx *gorm.DB) error {
		return tx.AutoMigrate(&model.OrderItem{})
	},
	Rollback: func(tx *gorm.DB) error {
		return tx.AutoMigrate(&model.OrderItem{})
	},
}
