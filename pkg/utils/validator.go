package utils

import (
	"fmt"
	"regexp"
	"github.com/go-playground/validator/v10"
)

var Validate      *validator.Validate
var alphaNumRegex = regexp.MustCompile(`^[a-zA-Z0-9\s]+$`)

func ValidateAlphaNum(str string) bool {
	return alphaNumRegex.MatchString(str)
}

func InitValidator() {
	Validate = validator.New()
}
func FormatValidationErrors(err error) string {
	ve, ok := err.(validator.ValidationErrors)
	if !ok || len(ve) == 0 {
		return "validation issue :- contact us"
	}
	e := ve[0]
	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s field is required", e.Field())
	case "email":
		return fmt.Sprintf("%s field is invalid email format", e.Field())
	case "endswith":
		return fmt.Sprintf("%s field must end with @vitstudent.ac.in", e.Field())
	case "url":
		return fmt.Sprintf("%s field is invalid URL format", e.Field())
	case "len":
		return fmt.Sprintf("%s field is invalid length", e.Field())
	case "alphanum":
		return fmt.Sprintf("%s field must contain only letters or numbers", e.Field())
	default:
		return fmt.Sprintf("%s field is invalid", e.Field())
	}
}

