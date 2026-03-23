package dto

// FavoriteReq represents a request to add a product to favorites
// swagger:model FavoriteReq
type FavoriteReq struct {
	ProductID uint `json:"product_id" validate:"gte=1"` // Product ID
}

// FavoriteResp represents user's favorite products
// swagger:model FavoriteResp
type FavoriteResp struct {
	Products []Product `json:"products"` // List of favorite products
}
