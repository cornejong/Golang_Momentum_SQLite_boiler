package http

import (
	"crypto/tls"
	"errors"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"corne.dev/boilerplates/go_momentum/app"
	"corne.dev/boilerplates/go_momentum/app/constants"
	app_middleware "corne.dev/boilerplates/go_momentum/http/middleware"
	"corne.dev/boilerplates/go_momentum/http/responders"
	"corne.dev/boilerplates/go_momentum/http/routes"
	"corne.dev/boilerplates/go_momentum/http/session"
	"corne.dev/boilerplates/go_momentum/internal/httputil"
	"corne.dev/boilerplates/go_momentum/internal/httputil/certs"
	"corne.dev/boilerplates/go_momentum/internal/httputil/middleware"
	"corne.dev/boilerplates/go_momentum/internal/httputil/sessions"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/acme/autocert"
)

func NewServer(opts ...ServerOption) (*http.Server, error) {
	options := NewServerOptions(opts...)
	config := app.GetConfiguration()

	if config == nil {
		// TODO: Probably wanna have this function return an error instead of panic-ing...
		panic("Trying to start the server before configuration is loaded")
	}

	router := mux.NewRouter()
	routes.RegisterAllRoutes(router)

	router.PathPrefix("/assets/").
		Handler(http.StripPrefix("/assets/", middleware.ViteProxyMiddleware(http.FileServer(http.Dir("web/dist/assets")))))

	// ###################################################
	// #               Setup the session
	// ###################################################
	session.Sessions.Init(
		sessions.WithName[*session.Session]("SessionID"),
		sessions.WithNewSessionFunc(session.NewSession),
		// sessions.WithLifetime[*session.Session](time.Duration(time.Hour*8)),
		sessions.WithLifetime[*session.Session](time.Duration(time.Minute*17)),
		sessions.WithContextKey[*session.Session](constants.SessionContextKey),
		sessions.WithCleanup[*session.Session](time.Minute*15),

		sessions.WithPersistedSessions(
			sessions.NewFilePersistenceDriver[*session.Session](
				config.Server.SessionDirectory,
				".session.bin",
			),
		),
	)

	// ###################################################
	// #              Ratelimiter pools
	// ###################################################

	rateLimiterKeyGenerator := func(r *http.Request) string {
		// Check if we have an active session
		// if so, use the user id
		// else
		return httputil.IpBasedKeyGenerator(r)
	}

	httputil.RegisterRateLimiterPool(httputil.NewRateLimiterPool("default",
		httputil.WithKeyGenerator(rateLimiterKeyGenerator),
		httputil.WithDefaultLimit(60),
		httputil.WithDefaultBurst(10),
	))

	httputil.RegisterRateLimiterPool(httputil.NewRateLimiterPool("auth",
		httputil.WithKeyGenerator(rateLimiterKeyGenerator),
		httputil.WithDefaultLimit(30),
		httputil.WithDefaultBurst(1),
	))

	// ###################################################
	// #                   Middleware
	// ###################################################
	router.Use(middleware.RecoveryMiddleware)

	if len(options.whitelistedHosts) > 0 {
		router.Use(middleware.HostWhitelistMiddleware(options.whitelistedHosts...))
	}

	// if options.enableGzipCompression {
	// 	router.Use(middleware.GzipMiddleware)
	// }

	router.Use(session.Sessions.LoadSessionMiddleware)
	router.Use(app_middleware.InitializeRequestMiddleware)
	router.Use(middleware.CompressorMiddleware)

	// ###################################################
	// #                 Handlers
	// ###################################################
	responders.HTMLErrorTemplate = options.errorTemplate
	router.NotFoundHandler = http.HandlerFunc(responders.NotFoundResponder)
	router.MethodNotAllowedHandler = http.HandlerFunc(responders.NotAllowedResponder)

	server := &http.Server{
		Handler:      router,
		Addr:         options.address,
		WriteTimeout: options.writeTimeout,
		ReadTimeout:  options.readTimeout,
		IdleTimeout:  options.idleTimeout,
	}

	if options.CertManager != nil && !config.IsDevelopment() {
		server.TLSConfig = &tls.Config{
			GetCertificate: options.CertManager.GetCertificate,
		}
	} else {
		certFile := filepath.Join(config.Server.CertificateDirectory, "dev-cert.pem")
		keyFile := filepath.Join(config.Server.CertificateDirectory, "dev-key.pem")

		if _, err := os.Stat(certFile); os.IsNotExist(err) {
			if err := os.MkdirAll(config.Server.CertificateDirectory, 0700); err != nil {
				return nil, err
			}
			if err := certs.GenerateSelfSigned(certFile, keyFile); err != nil {
				return nil, err
			}
		}

		server.TLSConfig = &tls.Config{
			GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
				cert, err := tls.LoadX509KeyPair(certFile, keyFile)
				if err != nil {
					return nil, err
				}

				return &cert, nil
			},
		}
	}

	return server, nil
}

// ###################################################
// #               ServerOptions
// ###################################################

type ServerOption func(*ServerOptions) error
type ServerOptions struct {
	address      string
	readTimeout  time.Duration
	writeTimeout time.Duration
	idleTimeout  time.Duration

	enableGzipCompression bool
	whitelistedHosts      []string
	rateLimiterPools      []*httputil.RateLimiterPool
	errorTemplate         template.HTML

	CertManager *autocert.Manager
}

func NewServerOptions(opts ...ServerOption) *ServerOptions {
	options := &ServerOptions{
		address:      ":80",
		readTimeout:  5 * time.Second,
		writeTimeout: 5 * time.Second,
		idleTimeout:  5 * time.Second,

		enableGzipCompression: true,
		whitelistedHosts:      []string{},
		rateLimiterPools:      []*httputil.RateLimiterPool{},
	}

	for _, option := range opts {
		option(options)
	}

	return options
}

func WithAddress(address string) ServerOption {
	return func(so *ServerOptions) error {
		so.address = address
		return nil
	}
}

func WithHostWhitelist(hostnames ...string) ServerOption {
	return func(so *ServerOptions) error {
		so.whitelistedHosts = append(so.whitelistedHosts, hostnames...)
		return nil
	}
}

func WithGzipCompression(enable bool) ServerOption {
	return func(so *ServerOptions) error {
		so.enableGzipCompression = enable
		return nil
	}
}

func WithRateLimiterPool(pool *httputil.RateLimiterPool) ServerOption {
	return func(so *ServerOptions) error {
		so.rateLimiterPools = append(so.rateLimiterPools, pool)
		return nil
	}
}

func WithErrorHTMLTemplate(template template.HTML) ServerOption {
	return func(so *ServerOptions) error {
		so.errorTemplate = template
		return nil
	}
}

func WithAutoCertDomainPolicy(policy *certs.DomainPolicy) ServerOption {
	return func(so *ServerOptions) error {
		config := app.GetConfiguration()
		if config == nil {
			return errors.New("[Server][WithAutoCertDomainPolicy] tried to obtain configuration before its loaded")
		}

		so.CertManager = &autocert.Manager{
			Cache:      autocert.DirCache(config.Server.CertificateDirectory),
			Prompt:     autocert.AcceptTOS,
			HostPolicy: policy.AllowHost,
		}

		return nil
	}
}
