package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type RequestBodyContextKey string

var (
	ErrNoBodyInContext                          = errors.New("no body in context")
	ErrBodyNotOfGivenType                       = errors.New("body is not of given type")
	RequestBodyInContext  RequestBodyContextKey = "body"
)

func RequestBody[T any]() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "unreadable request body", http.StatusBadRequest)
				// util.RenderApiError(w, http.StatusBadRequest, "Unreadable request body", []string{fmt.Sprint(err)})
				return
			}

			var request T
			decoder := json.NewDecoder(bytes.NewReader(body))
			if err := decoder.Decode(&request); err != nil {
				http.Error(w, "UnParseable JSON", http.StatusBadRequest)
				// util.RenderApiError(w, http.StatusBadRequest, "UnParseable JSON", []string{fmt.Sprint(err)})
				return
			}

			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), RequestBodyInContext, request)))
		})
	}
}

func GetBodyFromRequest[T any](r *http.Request) (T, error) {
	var empty T
	var bodyI any

	if bodyI = r.Context().Value(RequestBodyInContext); bodyI == nil {
		return empty, ErrNoBodyInContext
	}

	if body, ok := bodyI.(T); ok {
		return body, nil
	}

	return empty, ErrBodyNotOfGivenType
}
