package momentum

import (
	"errors"
	"net/http"
)

var (
	ErrNoGlobalMomentum = errors.New("global momentum is nil")
)

func Render(w http.ResponseWriter, r *http.Request, title string, component string, props interface{}) {
	if GlobalMomentum == nil {
		DefaultErrorResponder(w, r, ErrNoGlobalMomentum)
		return
	}

	GlobalMomentum.Render(w, r, title, component, props)
}
