package phone

import "testing"

func TestNormalizeUzbekPhone(t *testing.T) {
	tests := []string{
		"+998901234567",
		"+998 90 123 45 67",
		"90 123 45 67",
		"901234567",
	}

	for _, value := range tests {
		result, err := Normalize(value, "UZ")
		if err != nil {
			t.Fatalf(
				"Normalize(%q): %v",
				value,
				err,
			)
		}

		if result != "+998901234567" {
			t.Errorf(
				"Normalize(%q) = %q",
				value,
				result,
			)
		}
	}
}
