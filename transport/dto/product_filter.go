package dto

// ProductFilter represents filtering options for products
// swagger:model ProductFilter
type ProductFilter struct {
	Brands     []string  `form:"brand" validate:"omitempty,dive,required"`          // Filter by brands
	Storage    []string  `form:"storage" validate:"omitempty,dive,required"`        // Filter by storage
	MinPrice   float64   `form:"min-price" validate:"omitempty,gte=0"`              // Minimum price
	MaxPrice   float64   `form:"max-price" validate:"omitempty,gte=0"`              // Maximum price
	Colors     []string  `form:"color" validate:"omitempty,dive,required"`          // Filter by colors
	ScreenSize []float64 `form:"screen-size" validate:"omitempty,dive,gte=3,lte=8"` // Screen sizes

	Sort   string `form:"sort" validate:"omitempty,oneof=asc desc"` // Sorting
	Limit  int    `form:"limit" validate:"omitempty,gt=0"`          // Pagination limit
	Offset int    `form:"offset" validate:"omitempty,gte=0"`        // Pagination offset
}
