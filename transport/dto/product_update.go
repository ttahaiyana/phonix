package dto

// UpdateProduct represents product fields to update
// swagger:model UpdateProduct
type UpdateProduct struct {
	Name        *string  `json:"name,omitempty" validate:"required,min=2,max=128"`
	Brand       *string  `json:"brand,omitempty" validate:"required,min=2,max=64"`
	Price       *float64 `json:"price,omitempty" validate:"required,gt=0"`
	Stock       *uint    `json:"stock,omitempty" validate:"required"`
	Color       *string  `json:"color,omitempty" validate:"required,alpha"`
	Storage     *string  `json:"storage,omitempty" validate:"required,storage"`
	ScreenSize  *float64 `json:"screen_size,omitempty" validate:"required,gte=4,lte=7"`
	ImageURL    *string  `json:"image_url,omitempty" validate:"omitempty,image"`
	Description *string  `json:"description,omitempty"`
}

const (
	name       = "name"
	brand      = "brand"
	price      = "price"
	stock      = "stock"
	color      = "color"
	storage    = "storage"
	screenSize = "screen_size"

	imageURL = "image_url"

	description = "description"
)

func MapUpdateProduct(fieldsToUpdate *UpdateProduct) map[string]any {
	updates := make(map[string]any)
	if fieldsToUpdate.Name != nil {
		updates[name] = *fieldsToUpdate.Name
	}
	if fieldsToUpdate.Brand != nil {
		updates[brand] = *fieldsToUpdate.Brand
	}
	if fieldsToUpdate.Price != nil {
		updates[price] = *fieldsToUpdate.Price
	}
	if fieldsToUpdate.Stock != nil {
		updates[stock] = *fieldsToUpdate.Stock
	}
	if fieldsToUpdate.Color != nil {
		updates[color] = *fieldsToUpdate.Color
	}
	if fieldsToUpdate.Storage != nil {
		updates[storage] = *fieldsToUpdate.Storage
	}
	if fieldsToUpdate.ScreenSize != nil {
		updates[screenSize] = *fieldsToUpdate.ScreenSize
	}
	if fieldsToUpdate.Description != nil {
		updates[description] = *fieldsToUpdate.Description
	}
	if fieldsToUpdate.ImageURL != nil {
		updates[imageURL] = *fieldsToUpdate.ImageURL
	}

	return updates
}
