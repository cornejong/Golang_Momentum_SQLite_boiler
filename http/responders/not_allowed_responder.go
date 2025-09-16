package responders

import (
	"net/http"

	"github.com/cornejong/goproblem/problem"
)

func NotAllowedResponder(w http.ResponseWriter, r *http.Request) {
	// if r.Header.Get("X-Momentum") == "true" {
	// 	momentum.Render(w, r, "Method Not allowed", "Errors/NotAllowed", nil)
	// 	return
	// }

	switch r.Header.Get("Accept") {
	case "application/problem+json":
	case "application/json":
		problem.From(problem.MethodNotAllowedProblem).RespondWithProblem(w, r)

	case "text/html":
	default:
		http.Error(w, problem.MethodNotAllowedProblem.Title, http.StatusMethodNotAllowed)
	}
}
