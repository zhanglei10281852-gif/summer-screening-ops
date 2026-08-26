package metrics

import "net/http"

func Instrument(reg *Registry, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.Requests.Add(1); next.ServeHTTP(w, r) })
}
