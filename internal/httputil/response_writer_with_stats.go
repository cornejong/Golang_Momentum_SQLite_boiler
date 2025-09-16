package httputil

import (
	"bufio"
	"net"
	"net/http"
	"time"
)

// ResponseWriterWithStats wraps an http.ResponseWriter to track response stats.
type ResponseWriterWithStats struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
	startTime    time.Time
}

// NewResponseWriterWithStats creates a new instance wrapping the original ResponseWriter.
func NewResponseWriterWithStats(w http.ResponseWriter) *ResponseWriterWithStats {
	return &ResponseWriterWithStats{
		ResponseWriter: w,
		statusCode:     http.StatusOK, // Default status
		startTime:      time.Now(),
	}
}

// WriteHeader captures the response status code.
func (r *ResponseWriterWithStats) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

// Write tracks the number of bytes written.
func (r *ResponseWriterWithStats) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.bytesWritten += n
	return n, err
}

// Flush implements http.Flusher (if supported by the underlying ResponseWriter).
func (r *ResponseWriterWithStats) Flush() {
	if flusher, ok := r.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Hijack implements http.Hijacker (if supported by the underlying ResponseWriter).
func (r *ResponseWriterWithStats) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := r.ResponseWriter.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, http.ErrNotSupported
}

// Push implements http.Pusher (if supported by the underlying ResponseWriter).
func (r *ResponseWriterWithStats) Push(target string, opts *http.PushOptions) error {
	if pusher, ok := r.ResponseWriter.(http.Pusher); ok {
		return pusher.Push(target, opts)
	}
	return http.ErrNotSupported
}

// StatusCode returns the recorded status code.
func (r *ResponseWriterWithStats) StatusCode() int {
	return r.statusCode
}

// BytesWritten returns the number of bytes written.
func (r *ResponseWriterWithStats) BytesWritten() int {
	return r.bytesWritten
}

// Duration returns the total duration of the request.
func (r *ResponseWriterWithStats) Duration() time.Duration {
	return time.Since(r.startTime)
}
