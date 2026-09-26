package httpx

import "strings"

func BearerToken(
	header string,
) (string, bool) {
	const prefix = "Bearer "

	if !strings.HasPrefix(
		header,
		prefix,
	) {
		return "", false
	}

	token := strings.TrimSpace(
		strings.TrimPrefix(
			header,
			prefix,
		),
	)

	if token == "" {
		return "", false
	}

	return token, true
}
