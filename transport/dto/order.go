package dto

// OrderReq represents a request to create an order
// swagger:model OrderReq
type OrderReq struct {
	Address *Address       `json:"new_address" validate:"required"`           // Delivery address
	Items   []*CartItemReq `json:"cart_items" validate:"required,min=1,dive"` // Items in order
}

// OrderResp represents a created order
// swagger:model OrderResp
type OrderResp struct {
	OrderID uint            `json:"order_id"` // Order ID
	UserID  uint            `json:"user_id"`  // User ID
	Address *Address        `json:"address"`  // Delivery address
	Status  string          `json:"status"`   // Order status
	Total   float64         `json:"total"`    // Total price
	Items   []OrderItemResp `json:"items"`    // Items in order
}
