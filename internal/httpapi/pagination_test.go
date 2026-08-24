package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestParsePage(t *testing.T) {
	r := httptest.NewRequest("GET", "/x?limit=200&offset=-4", nil)
	p := parsePage(r)
	if p.Limit != 100 || p.Offset != 0 {
		t.Fatal(p)
	}
	r = httptest.NewRequest("GET", "/x", nil)
	p = parsePage(r)
	if p.Limit != 20 {
		t.Fatal(p)
	}
}
