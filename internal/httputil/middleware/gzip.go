package middleware

import (
	"bufio"
	"compress/gzip"
	"io"
	"net"
	"net/http"
	"strings"
)

// gzipResponseWriter wraps http.ResponseWriter and retains important features
type gzipResponseWriter struct {
	http.ResponseWriter
	writer io.Writer
	gz     *gzip.Writer
}

// Write passes data through the Gzip writer before writing to the client
func (g *gzipResponseWriter) Write(b []byte) (int, error) {
	return g.writer.Write(b)
}

// Flush ensures buffered data is sent to the client immediately
func (g *gzipResponseWriter) Flush() {
	if flusher, ok := g.ResponseWriter.(http.Flusher); ok {
		g.gz.Flush()
		flusher.Flush()
	}
}

// Hijack allows the underlying connection to be taken over (needed for WebSockets, etc.)
func (g *gzipResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := g.ResponseWriter.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, http.ErrNotSupported
}

// GzipMiddleware compresses responses for clients that support Gzip
func GzipMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}

		if w.Header().Get("Content-Encoding") != "" {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Vary", "Accept-Encoding")

		gz := gzip.NewWriter(w)
		defer gz.Close()

		gzWriter := &gzipResponseWriter{ResponseWriter: w, writer: gz, gz: gz}
		next.ServeHTTP(gzWriter, r)
	})
}
