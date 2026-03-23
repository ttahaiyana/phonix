package dto

// Profile represents user's profile data
// swagger:model Profile
type Profile struct {
	Firstname *string `json:"firstname,omitempty" validate:"alpha"`
	Lastname  *string `json:"lastname,omitempty" validate:"alpha"`
	Email     *string `json:"email,omitempty" validate:"required,email"`
	Phone     *string `json:"phone,omitempty" validate:"required,phone"`
}
