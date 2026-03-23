package converter

import (
	"github.com/ttahaiyana/phonix/model"
	"github.com/ttahaiyana/phonix/transport/dto"
)

func ProductToDTO(p *model.Product) *dto.Product {
	return &dto.Product{
		ID:         p.ID,
		Name:       p.Name,
		Brand:      p.Brand,
		Price:      p.Price,
		Stock:      p.Stock,
		Color:      p.Color,
		Storage:    p.Storage,
		ScreenSize: p.ScreenSize,

		ImageURL: p.ImageURL,

		Description: p.Description,
	}
}

func DTOToProduct(p *dto.Product) *model.Product {
	return &model.Product{
		Name:       p.Name,
		Brand:      p.Brand,
		Price:      p.Price,
		Stock:      p.Stock,
		Color:      p.Color,
		Storage:    p.Storage,
		ScreenSize: p.ScreenSize,

		ImageURL: "/uploads/" + p.ImageURL,

		Description: p.Description,
	}
}
