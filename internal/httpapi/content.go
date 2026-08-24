package httpapi

import (
	"net/http"
	"strings"
)

func requireJSON(r *http.Request) bool {
	value := r.Header.Get("Content-Type")
	return value == "" || strings.HasPrefix(value, "application/json")
}
