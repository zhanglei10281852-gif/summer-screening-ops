package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestContentType(t *testing.T) {
	r := httptest.NewRequest("POST", "/", nil)
	if !requireJSON(r) {
		t.Fatal("empty type rejected")
	}
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	if !requireJSON(r) {
		t.Fatal("json rejected")
	}
	r.Header.Set("Content-Type", "text/plain")
	if requireJSON(r) {
		t.Fatal("text accepted")
	}
}
