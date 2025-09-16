package responders

import (
	"net/http"

	"github.com/cornejong/goproblem/problem"
)

func NotFoundResponder(w http.ResponseWriter, r *http.Request) {
	switch r.Header.Get("Accept") {
	case "application/problem+json":
	case "application/json":
		problem.From(problem.NotFoundProblem).RespondWithProblem(w, r)

	case "text/html":
	default:
		// TODO: Use the pretty default error renderer
		http.Error(w, problem.NotFoundProblem.Title, http.StatusNotFound)

	}
}
