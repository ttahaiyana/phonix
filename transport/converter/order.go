package converter

import (
	"github.com/ttahaiyana/phonix/model"
	"github.com/ttahaiyana/phonix/repositories"
	"github.com/ttahaiyana/phonix/transport/dto"
)

func OrderItemsToDTO(items []*model.OrderItem) []dto.OrderItemResp {
	dto := make([]dto.OrderItemResp, len(items))
	for i := range len(items) {
		dto[i] = *orderItemToDTO(items[i])
	}
	return dto
}

func OrderToDTO(order *model.Order, productRepo *repositories.ProductRepository) *dto.OrderResp {
	resp := &dto.OrderResp{
		UserID:  order.UserID,
		Address: AddressToDTO(order.Address),
		Status:  order.Status,
		Total:   order.Total,
	}

	for _, item := range order.Items {
		product, _ := productRepo.GetByID(item.ProductID)
		resp.Items = append(resp.Items, dto.OrderItemResp{
			Product:  ProductToDTO(product),
			Quantity: item.Quantity,
			Price:    item.Price,
		})
	}

	return resp
}

func DTOToOrderItems(items []dto.OrderItemReq) []model.OrderItem {
	models := make([]model.OrderItem, len(items))
	for i := range items {
		models[i] = *dtoToOrderItem(&items[i])
	}
	return models
}
