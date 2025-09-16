package httputil

import "net/http"

func RedirectHandler(statusCode int, target string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Location", target)
		w.WriteHeader(statusCode)
	}
}
