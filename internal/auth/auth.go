package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetApikey(header http.Header) (string, error) {
	val := header.Get("Authorization")
	if val == "" {
		return "", errors.New("no auth info provided, please log in")
	}
	vals := strings.Split(val, " ")
	if len(vals) != 2 {
		return "", errors.New("maformed auth header")
	}
	if vals[0] != "ApiKey" {
		return "", errors.New("malformed first part of the auth header")
	}
	return vals[1], nil
}
