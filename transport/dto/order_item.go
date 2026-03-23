package dto

// OrderItemReq represents an order item request
// swagger:model OrderItemReq
type OrderItemReq struct {
	ProductID uint `json:"product_id" validate:"required, gte=1"` // Product ID
	Quantity  uint `json:"quantity" validate:"gte=1"`             // Quantity
}

// OrderItemResp represents an item in the order
// swagger:model OrderItemResp
type OrderItemResp struct {
	OrderID  uint     `json:"order_id"` // Order ID
	Product  *Product `json:"product"`  // Product details
	Quantity uint     `json:"quantity"` // Quantity
	Price    float64  `json:"price"`    // Price for item
}
