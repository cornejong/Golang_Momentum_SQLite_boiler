package middleware

import "net/http"

type ErrorReturnableHandlerFunc func(w http.ResponseWriter, r *http.Request) error

func ErrorReturnable(handler ErrorReturnableHandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := handler(w, r)
		if err != nil {

		}
	})
}
