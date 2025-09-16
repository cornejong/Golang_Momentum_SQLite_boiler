package middleware

import (
	"bufio"
	"io"
	"net"
	"net/http"

	"github.com/andybalholm/brotli"
)

// compressorResponseWriter wraps http.ResponseWriter and retains important features
type compressorResponseWriter struct {
	http.ResponseWriter
	writer io.WriteCloser
}

// Write passes data through the Brotli writer before writing to the client
func (g *compressorResponseWriter) Write(b []byte) (int, error) {
	return g.writer.Write(b)
}

// Flush ensures buffered data is sent to the client immediately
func (g *compressorResponseWriter) Flush() {
	if flusher, ok := g.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Hijack allows the underlying connection to be taken over (needed for WebSockets, etc.)
func (g *compressorResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := g.ResponseWriter.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, http.ErrNotSupported
}

// CompressorMiddleware compresses responses for clients that support either GZip or Brotli
func CompressorMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writer := brotli.HTTPCompressor(w, r)
		defer writer.Close()

		brWriter := &compressorResponseWriter{ResponseWriter: w, writer: writer}
		next.ServeHTTP(brWriter, r)
	})
}
