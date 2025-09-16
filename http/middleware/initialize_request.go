package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"corne.dev/boilerplates/go_momentum/app/constants"
	"corne.dev/boilerplates/go_momentum/internal/httputil"
	"github.com/oklog/ulid/v2"
)

var RequestIDs map[*http.Request]string
var RequestLoggers map[*http.Request]*slog.Logger

func init() {
	RequestLoggers = make(map[*http.Request]*slog.Logger)
}

func InitializeRequestMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			next.ServeHTTP(w, r)
			return
		}

		rw := httputil.NewResponseWriterWithStats(w)

		var id string
		var ok bool
		if id, ok = RequestIDs[r]; !ok {
			id = ulid.Make().String()
		} else {
			id = RequestIDs[r]
		}

		r = httputil.RequestAddContextValues(r, map[any]any{
			constants.RequestIdentifierContextKey: id,
		})

		if _, ok := RequestLoggers[r]; !ok {
			RequestLoggers[r] = slog.Default().
				With("RequestID", id).
				With("RequestMethod", r.Method).
				With("RequestPath", r.URL.Path)
		}

		//if ses := session.Sessions.GetSessionFromCtx(r); ses != nil {
		//	RequestLoggers[r] = RequestLoggers[r].With("UserID", ses.User.ID)
		//}

		RequestLoggers[r].Info("[Router] Request Started")

		w.Header().Add("X-Request-Identifier", id)
		next.ServeHTTP(rw, r)

		// TODO: Humanize the bytes written
		RequestLoggers[r].Info("[Router] Request Finished", "ResponseCode", rw.StatusCode(), "BytesWritten", rw.BytesWritten(), "duration", rw.Duration().String())

		// Cleanup the logger
		delete(RequestLoggers, r)
	})
}

func GetLoggerForRequest(r *http.Request) *slog.Logger {
	return RequestLoggers[r]
}
