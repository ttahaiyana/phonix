package db

import (
	"github.com/ttahaiyana/phonix/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DB struct {
	Conn *gorm.DB
}

func NewDB(config *config.Config) (*DB, error) {
	db, err := gorm.Open(postgres.Open(config.Database.DSN()), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return &DB{
		Conn: db,
	}, nil
}
