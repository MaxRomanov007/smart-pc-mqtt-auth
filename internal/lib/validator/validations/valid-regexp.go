package validations

import (
	"fmt"
	"regexp"

	"github.com/go-playground/validator/v10"
)

const ValidRegexpValidationTag = "valid_regexp"

func RegisterValidRegexp(validator *validator.Validate) error {
	const op = "lib.validator.validations.RegisterValidRegexp"

	err := validator.RegisterValidation(ValidRegexpValidationTag, ValidRegexp())
	if err != nil {
		return fmt.Errorf("%w: failed to register validation: %s", err, op)
	}

	return nil
}

func ValidRegexp() validator.Func {
	return func(fl validator.FieldLevel) bool {
		value := fl.Field().String()
		if value == "" {
			return true
		}
		_, err := regexp.Compile(value)
		return err == nil
	}
}
