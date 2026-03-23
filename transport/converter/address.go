package converter

import (
	"github.com/ttahaiyana/phonix/model"
	"github.com/ttahaiyana/phonix/transport/dto"
)

func AddressToDTO(a *model.Address) *dto.Address {
	if a == nil {
		return nil
	}

	return &dto.Address{
		ID:        a.ID,
		Street:    a.Street,
		City:      a.City,
		Apartment: a.Apartment,
	}
}

func DTOToAddress(a *dto.Address) *model.Address {
	if a == nil {
		return nil
	}

	return &model.Address{
		Street:    a.Street,
		City:      a.City,
		Apartment: a.Apartment,
	}
}
