package converter

import (
	"github.com/ttahaiyana/phonix/model"
	"github.com/ttahaiyana/phonix/transport/dto"
)

func orderItemToDTO(o *model.OrderItem) *dto.OrderItemResp {
	return &dto.OrderItemResp{
		OrderID:  o.OrderID,
		Product:  ProductToDTO(&o.Product),
		Quantity: o.Quantity,
		Price:    o.Price,
	}
}

func dtoToOrderItem(o *dto.OrderItemReq) *model.OrderItem {
	return &model.OrderItem{
		ProductID: o.ProductID,
		Quantity:  o.Quantity,
	}
}
