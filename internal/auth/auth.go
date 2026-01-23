package auth

import (
	"errors"
	"net/http"
	"strings"
)

// GetAPIKey extracts the API key from the request headers.
// Example:
// Authorization: ApiKey {insert_API_Key_Here}
func GetAPIKey(headers http.Header) (string, error) {
	val := headers.Get("Authorization")
	if val == "" {
		return "", errors.New("No authentication info found")
	}

	vals := strings.Split(val, " ")
	if len(vals) != 2 {
		return "", errors.New("Invalid authentication info format")
	}

	if vals[0] != "ApiKey" {
		return "", errors.New("Invalid first part of auth header")
	}
	return vals[1], nil
}
