package dto

// RegisterRequest represents a registration request
// swagger:model RegisterRequest
type RegisterRequest struct {
	Email     string `json:"email" validate:"required,email"`
	Phone     string `json:"phone" validate:"required,phone"`
	Firstname string `json:"first_name" validate:"required,letter"`
	Lastname  string `json:"last_name" validate:"required,letter"`
	Password  string `json:"password" validate:"required,password"`
}

// RegisterResponse represents a response after successful registration
// swagger:model RegisterResponse
type RegisterResponse struct {
	ID        uint   `json:"id"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Firstname string `json:"first_name"`
	Lastname  string `json:"last_name"`
}
