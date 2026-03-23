package servicies

import (
	"github.com/ttahaiyana/phonix/repositories"
	"github.com/ttahaiyana/phonix/transport/converter"
	"github.com/ttahaiyana/phonix/transport/dto"
	"gorm.io/gorm"
)

type FavoritesService struct {
	favoritesRepo *repositories.FavoritesRepository
}

func NewFavoritesService(db *gorm.DB) *FavoritesService {
	return &FavoritesService{
		favoritesRepo: repositories.NewFavoritesRepository(db),
	}
}

func (s *FavoritesService) GetAllFromFavorites(userID uint) (*dto.FavoriteResp, error) {
	favs, err := s.favoritesRepo.GetAll(userID)
	if err != nil {
		return nil, err
	}

	products := make([]dto.Product, len(favs))
	for i, f := range favs {
		p := f.Product
		products[i] = dto.Product{
			ID:          p.ID,
			Name:        p.Name,
			Brand:       p.Brand,
			Price:       p.Price,
			Stock:       p.Stock,
			Color:       p.Color,
			Storage:     p.Storage,
			ScreenSize:  p.ScreenSize,
			ImageURL:    p.ImageURL,
			Description: p.Description,
			IsFavorite:  true,
		}
	}

	return &dto.FavoriteResp{Products: products}, nil
}

func (s *FavoritesService) AddItemToFavorites(userID, productID uint) (*dto.Product, error) {
	fav, err := s.favoritesRepo.Add(userID, productID)
	if err != nil {
		return nil, err
	}

	product := converter.ProductToDTO(&fav.Product)
	product.IsFavorite = true

	return product, nil
}

func (s *FavoritesService) RemoveItemFromFavorites(userID, productID uint) error {
	err := s.favoritesRepo.Delete(userID, productID)
	if err != nil {
		return err
	}

	return nil
}
