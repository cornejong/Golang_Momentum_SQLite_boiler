package httputil

import (
	"context"
	"net/http"
)

func RequestAddContextValues(r *http.Request, ctxValues map[any]any) *http.Request {
	ctx := r.Context()

	for key, value := range ctxValues {
		ctx = context.WithValue(ctx, key, value)
	}

	return r.WithContext(ctx)
}
