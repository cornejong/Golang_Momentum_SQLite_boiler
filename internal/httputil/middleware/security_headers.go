package middleware

import "net/http"

// SecurityMiddleware adds security-related headers
func SecurityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")           // Prevent clickjacking
		w.Header().Set("X-XSS-Protection", "1; mode=block") // XSS protection
		w.Header().Set("X-Content-Type-Options", "nosniff") // Prevent MIME sniffing
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'") // Adjust as needed

		next.ServeHTTP(w, r)
	})
}
