package dto

// LoginRequest represents a request for login
// swagger:model LoginRequest
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`    // User email
	Password string `json:"password" validate:"required,min=8"` // User password
}

// LoginResponse represents a response after successful login
// swagger:model LoginResponse
type LoginResponse struct {
	AccessToken  string `json:"access_token"`  // JWT access token
	RefreshToken string `json:"refresh_token"` // JWT refresh token
}
