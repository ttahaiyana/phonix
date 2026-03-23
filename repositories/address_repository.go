package repositories

import (
	"fmt"

	"github.com/ttahaiyana/phonix/model"
	"gorm.io/gorm"
)

type AddressRepository struct {
	db *gorm.DB
}

func NewAddressRepository(db *gorm.DB) *AddressRepository {
	return &AddressRepository{
		db: db,
	}
}

func (r *AddressRepository) Add(address *model.Address) (*model.Address, error) {
	op := "AddressRepository.Add: "

	if err := r.db.Create(address).Error; err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	return address, nil
}
