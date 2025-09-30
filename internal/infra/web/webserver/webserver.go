package webserver

import (
	"context"
	"gorm.io/gorm"
	"net/http"
	"template/internal/infra/web/middlewares"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type WebServer struct {
	Router        chi.Router
	Handlers      map[string]http.HandlerFunc
	WebServerPort string
	SrvErr        chan error
	server        *http.Server
}

func NewWebServer(serverPort string) *WebServer {
	return &WebServer{
		Router:        chi.NewRouter(),
		Handlers:      make(map[string]http.HandlerFunc),
		WebServerPort: serverPort,
		SrvErr:        make(chan error, 1),
		server:        nil,
	}
}

func (s *WebServer) SetDefaultConfigurations(db *gorm.DB) {
	s.Router.Use(middleware.Logger)
	s.Router.Use(middleware.Recoverer)
	s.Router.Use(middlewares.SetDatabaseMiddleware(db))
	s.Router.Use(cors.Handler(cors.Options{
		// AllowedOrigins:   []string{"https://foo.com"}, // Use this to allow specific origin hosts
		AllowedOrigins: []string{"https://*", "http://*"},
		// AllowOriginFunc:  func(r *http.Request, origin string) bool { return true },
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))
}

func (s *WebServer) Start() {
	s.server = &http.Server{
		Addr:              ":" + s.WebServerPort,
		ReadHeaderTimeout: 5 * time.Second,
		Handler:           s.Router,
	}

	s.SrvErr <- s.server.ListenAndServe()
}

func (s *WebServer) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
