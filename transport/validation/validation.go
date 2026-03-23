package validation

import (
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

const (
	passwordConstraint = "^[A-Za-z\\d@$!%*#?&]{8,}$"
	phoneConstraint    = "^\\+375(25|29|33|44)\\d{7}$"
)

const (
	passwordTag = "password"
	phoneTag    = "phone"
	imageTag    = "image"
	storageTag  = "storage"
	letterTag   = "letter"
)

var (
	passwordRe = regexp.MustCompile(passwordConstraint)
	phoneRe    = regexp.MustCompile(phoneConstraint)
	letterRe   = regexp.MustCompile(`^[\p{L}]+$`)
)

type Validator struct {
	Validator *validator.Validate
}

func NewValidator() *Validator {
	v := validator.New()

	v.RegisterValidation(passwordTag, func(fl validator.FieldLevel) bool {
		return passwordRe.MatchString(fl.Field().String())
	})

	v.RegisterValidation(phoneTag, func(fl validator.FieldLevel) bool {
		return phoneRe.MatchString(fl.Field().String())
	})

	v.RegisterValidation(letterTag, func(f1 validator.FieldLevel) bool {
		return letterRe.MatchString(f1.Field().String())
	})

	v.RegisterValidation(imageTag, ValidateImageFile)

	v.RegisterValidation(storageTag, ValidateStorage)

	return &Validator{
		Validator: v,
	}
}

func ValidateImageFile(f1 validator.FieldLevel) bool {
	filename := f1.Field().String()
	if filename == "" {
		return false
	}

	allowedExts := []string{".jpg", ".jpeg", ".png", ".gif"}
	filename = strings.ToLower(filename)

	for _, ext := range allowedExts {
		if strings.HasSuffix(filename, ext) {
			return true
		}
	}

	return false
}

func ValidateStorage(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	s = strings.TrimSpace(strings.ToUpper(s))

	allowed := []string{"2GB", "4GB", "6GB", "8GB", "12GB", "16GB", "32GB", "64GB", "128GB", "256GB", "512GB"}

	for _, a := range allowed {
		if s == a {
			return true
		}
	}
	return false
}

func MapValidationError(err error) interface{} {
	errs := make(map[string]string)

	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return "validator internal error"
	}

	for _, e := range validationErrors {
		var msg string
		switch e.Tag() {
		case "required":
			msg = "field is required"
		case "min":
			msg = "value is too short"
		case "max":
			msg = "value is too long"
		case "letter":
			msg = "must contain only letters"
		case "email":
			msg = "invalid email"
		case "password":
			msg = "invalid password"
		case "phone":
			msg = "invalid phone number"
		case "image":
			msg = "invalid image file"
		case "storage":
			msg = "invalid storage option"
		default:
			msg = "invalid value"
		}

		errs[e.Field()] = msg
	}

	return errs
}
