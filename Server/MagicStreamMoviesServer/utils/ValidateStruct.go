package utils

import (
	"github.com/go-playground/validator/v10"
)

// Create a single instance of Validate, it caches struct info
var validate = validator.New()

func ValidateStruct[T any](payload T) error {
	err := validate.Struct(payload)
	if err != nil {
		// You can format errors here if you want to return a cleaner message to the client
		return err
	}
	return nil
}
