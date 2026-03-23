package db

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/ttahaiyana/phonix/migrations"
	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) error {
	m := gormigrate.New(db, gormigrate.DefaultOptions, migrations.AllMigrations)

	return m.Migrate()
}

func RollbackMigrations(db *gorm.DB) error {
	m := gormigrate.New(db, gormigrate.DefaultOptions, migrations.AllMigrations)

	return m.RollbackLast()
}
