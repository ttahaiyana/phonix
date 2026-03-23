package dto

// Address represents a user's address
// swagger:model Address
type Address struct {
	ID        uint   `json:"id,omitempty" validate:"gte=1"`                         // Address ID
	Street    string `json:"street,omitempty" validate:"alphanumunicode,max=64"`    // Streer name
	City      string `json:"city,omitempty" validate:"alphanumunicode,max=64"`      //City name
	House     string `json:"house" validate:"alphanumunicode,max=16"`               // House number
	Apartment string `json:"apartment,omitempty" validate:"alphanumunicode,max=32"` // Apartment number
}
