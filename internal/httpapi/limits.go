package httpapi

import (
	"io"
	"net/http"
)

func limitedBody(r *http.Request) io.ReadCloser {
	const max = 1 << 20
	r.Body = http.MaxBytesReader(nil, r.Body, max)
	return r.Body
}
