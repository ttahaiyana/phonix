package dto

// UpdateQuantityRequest represents quantity update for cart item
// swagger:model UpdateQuantityRequest
type UpdateQuantityRequest struct {
	Quantity int `json:"quantity" validate:"gte=1"`
}
