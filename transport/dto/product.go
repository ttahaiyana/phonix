package dto

// Product represents product data
// swagger:model Product
type Product struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name" validate:"required,min=2,max=128"`
	Brand       string  `json:"brand" validate:"required,min=2,max=64"`
	Price       float64 `json:"price" validate:"required,gt=0"`
	Stock       uint    `json:"stock" validate:"required"`
	Color       string  `json:"color" validate:"required,alpha"`
	Storage     string  `json:"storage" validate:"required,storage"`
	ScreenSize  float64 `json:"screen_size" validate:"required,gte=4,lte=7"`
	ImageURL    string  `json:"image_url" validate:"omitempty,image"`
	Description string  `json:"description,omitempty"`
	IsFavorite  bool    `json:"is_favorite,omitempty"`
}
