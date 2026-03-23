package converter

import (
	"github.com/ttahaiyana/phonix/model"
	"github.com/ttahaiyana/phonix/transport/dto"
)

func FavoritesToDTO(f []model.Favorite) *dto.FavoriteResp {
	if len(f) == 0 {
		return &dto.FavoriteResp{Products: []dto.Product{}}
	}

	dtos := make([]dto.Product, len(f))
	for i := range f {
		p := ProductToDTO(&f[i].Product)
		if p != nil {
			dtos[i] = *p
		}
	}

	return &dto.FavoriteResp{
		Products: dtos,
	}
}

func DTOToFavorite(userID uint, f *dto.FavoriteReq) *model.Favorite {
	return &model.Favorite{
		UserID:    userID,
		ProductID: f.ProductID,
	}
}
