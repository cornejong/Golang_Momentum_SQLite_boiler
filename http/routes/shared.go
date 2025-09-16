package routes

import (
	"github.com/gorilla/mux"
)

type RouteRegisterFunc func(*mux.Router)

var Routes []RouteRegisterFunc = []RouteRegisterFunc{}

// RegisterRoute registers a new route registration function to the Routes slice.
func RegisterRoute(fn RouteRegisterFunc) {
	Routes = append(Routes, fn)
}

// ClearRoutes clears the Routes slice, removing all registered route functions.
func ClearRoutes() {
	Routes = []RouteRegisterFunc{}
}

// GetRoutes returns the current list of registered route functions.
func GetRoutes() []RouteRegisterFunc {
	return Routes
}

// RegisterAllRoutes registers all routes in the Routes slice with the provided router.
func RegisterAllRoutes(router *mux.Router) {
	for _, registerFunc := range Routes {
		registerFunc(router)
	}
}
