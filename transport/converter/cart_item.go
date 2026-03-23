package converter

import (
	"github.com/ttahaiyana/phonix/model"
	"github.com/ttahaiyana/phonix/transport/dto"
)

func CartItemToDTO(c *model.CartItem) *dto.CartItemResp {
	return &dto.CartItemResp{
		Product:  *ProductToDTO(&c.Product),
		Quantity: c.Quantity,
	}
}

func DTOToCartItem(userID uint, c *dto.CartItemReq) *model.CartItem {
	return &model.CartItem{
		UserID:    userID,
		ProductID: c.ProductID,
		Quantity:  c.Quantity,
	}
}
