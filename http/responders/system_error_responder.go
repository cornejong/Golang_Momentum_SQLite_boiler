package responders

import "net/http"

func SystemErrorResponder(w http.ResponseWriter, r *http.Request, err error) {
	// TODO: Render the template with the variables
}
