package dto

// CartItemReq represents a request to add/update a product in the cart
// swagger:model CartItemReq
type CartItemReq struct {
	ProductID uint `json:"product_id"`                // Product ID
	Quantity  uint `json:"quantity" validate:"gte=1"` // Quantity to add
}

// CartItemResp represents an item in the cart
// swagger:model CartItemResp
type CartItemResp struct {
	Product  Product `json:"product"`  // Product details
	Quantity uint    `json:"quantity"` // Quantity in cart
}
