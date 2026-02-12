package validations

import (
	"fmt"
	"net"

	"github.com/go-playground/validator/v10"
)

const IpOrCidrValidationTag = "ip_or_cidr"

func RegisterIpOrCidr(validator *validator.Validate) error {
	const op = "lib.validator.validations.RegisterIpOrCidr"

	err := validator.RegisterValidation(IpOrCidrValidationTag, IpOrCidr())
	if err != nil {
		return fmt.Errorf("%w: failed to register validation: %s", err, op)
	}

	return nil
}

func IpOrCidr() validator.Func {
	return func(fl validator.FieldLevel) bool {
		value := fl.Field().String()
		if value == "" {
			return true
		}

		if _, _, err := net.ParseCIDR(value); err == nil {
			return true
		}

		if ip := net.ParseIP(value); ip != nil {
			return true
		}

		return false
	}
}
