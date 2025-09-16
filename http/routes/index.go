package routes

import (
	"net/http"

	"corne.dev/boilerplates/go_momentum/internal/httputil"
	"corne.dev/boilerplates/go_momentum/internal/momentum"
	"github.com/gorilla/mux"
)

func init() {
	RegisterRoute(func(router *mux.Router) {
		router.HandleFunc("", httputil.RedirectHandler(301, "/")).Methods(http.MethodGet)
		router.HandleFunc("/", handleIndex).
			Metadata("", "").
			Methods(http.MethodGet).
			Name("index")
	})
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	momentum.Render(w, r, "Welcome", "Welcome", map[string]any{})
}
