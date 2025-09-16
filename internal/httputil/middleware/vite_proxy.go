package middleware

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"corne.dev/boilerplates/go_momentum/app"
)

// ViteProxyMiddleware proxies requests to the Vite dev server for HMR support
func ViteProxyMiddleware(next http.Handler) http.Handler {
	config := app.GetConfiguration()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if config.Environment != app.DevelopmentEnvironment || !shouldProxyToVite(r.URL.Path, r) {
			next.ServeHTTP(w, r)
			return
		}

		viteServerURL, err := url.Parse(config.Frontend.ViteDevServerURL)
		if err != nil {
			log.Printf("Invalid Vite server URL: %v", err)
			http.Error(w, "Invalid Vite server URL", http.StatusInternalServerError)
			return
		}

		proxy := httputil.NewSingleHostReverseProxy(viteServerURL)

		r.URL.Host = viteServerURL.Host
		r.URL.Scheme = viteServerURL.Scheme

		r.Header.Set("X-Forwarded-Host", r.Header.Get("Host"))
		r.Host = viteServerURL.Host

		r.URL.Path = strings.TrimPrefix(r.URL.Path, "dist/")
		if strings.HasPrefix(r.URL.Path, "_js/") {
			r.URL.Path = strings.Replace(r.URL.Path, "_js/", "js/", 1)
		}

		proxy.ServeHTTP(w, r)
	})
}

// shouldProxyToVite determines if a request should be proxied to the Vite dev server
func shouldProxyToVite(path string, r *http.Request) bool {
	// Check for WebSocket upgrade requests (HMR)
	if strings.ToLower(r.Header.Get("Connection")) == "upgrade" &&
		strings.ToLower(r.Header.Get("Upgrade")) == "websocket" {
		return true
	}

	viteTargets := []string{
		"@", "node_modules/",
		"_js/", "dist/", "src/", "__vite_ping",
	}

	for _, target := range viteTargets {
		if strings.HasPrefix(path, target) {
			return true
		}
	}

	return false
}
