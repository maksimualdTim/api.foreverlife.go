package phone

import (
	"errors"

	"github.com/nyaruka/phonenumbers"
)

var ErrInvalidPhone = errors.New("invalid phone number")

func Normalize(value string, defaultRegion string) (string, error) {
	number, err := phonenumbers.Parse(value, defaultRegion)
	if err != nil {
		return "", ErrInvalidPhone
	}

	if !phonenumbers.IsValidNumber(number) {
		return "", ErrInvalidPhone
	}

	return phonenumbers.Format(
		number,
		phonenumbers.E164,
	), nil
}
