package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"

	"github.com/nikita-belan-01/todo_app/config"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/middleware"
	"github.com/nikita-belan-01/todo_app/pkg/logger"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	"github.com/swaggo/swag"
	"go.uber.org/zap"
)

type Server struct {
	mux    *http.ServeMux
	conf   *config.HTTPServer
	logger *logger.Logger

	middleware []middleware.Middleware
}

func New(
	conf *config.HTTPServer,
	logger *logger.Logger,
	middleware ...middleware.Middleware) *Server {
	return &Server{
		mux:        http.NewServeMux(),
		conf:       conf,
		logger:     logger.With(zap.String("component", "server")),
		middleware: middleware,
	}
}

func (s Server) Run(ctx context.Context) error {
	mux := middleware.ChainMiddleware(s.mux, s.middleware...)
	server := &http.Server{
		Addr:           fmt.Sprintf(":%d", s.conf.Port),
		ReadTimeout:    s.conf.ReadTimeout,
		WriteTimeout:   s.conf.WriteTimeout,
		IdleTimeout:    s.conf.IdleTimeout,
		MaxHeaderBytes: s.conf.MaxHeaderBytes,
		Handler:        mux,
	}

	ln, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen: %s: %w", server.Addr, err)
	}

	s.logger.Debug("HTTP server listening", zap.String("addr", ln.Addr().String()))

	errCh := make(chan error, 1)

	go func() {
		defer close(errCh)

		if err := server.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
		s.logger.Debug("shutting down HTTP server")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.conf.ShutdownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}

		s.logger.Debug("HTTP server stopped")

		return nil
	}
}

func (s *Server) RegisterAPIRouters(routers ...*ApiVersionRouter) {
	for _, router := range routers {
		prefix := fmt.Sprintf("/api/%s", router.apiVersion)

		s.mux.Handle(
			fmt.Sprintf("%s/", prefix),
			http.StripPrefix(prefix, router),
		)
	}
}

func (s *Server) RegisterSwagger() {
	const specPath = "/swagger/doc.json"

	s.mux.HandleFunc("GET "+specPath, func(w http.ResponseWriter, r *http.Request) {
		log := logger.FromContext(r.Context())

		doc, err := servedSwaggerDoc()
		if err != nil {
			log.Error("read swagger doc", logger.ErrorField(err))
			http.Error(w, "swagger spec is unavailable", http.StatusInternalServerError)

			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if _, err := w.Write(doc); err != nil {
			log.Error("write swagger doc", logger.ErrorField(err))
		}
	})

	s.mux.Handle("GET /swagger/", httpSwagger.Handler(
		httpSwagger.URL(specPath),
		httpSwagger.DefaultModelsExpandDepth(-1),
	))
}

func servedSwaggerDoc() ([]byte, error) {
	doc, err := swag.ReadDoc()
	if err != nil {
		return nil, err
	}

	var spec map[string]json.RawMessage
	if err := json.Unmarshal([]byte(doc), &spec); err != nil {
		return nil, fmt.Errorf("unmarshal swagger doc: %w", err)
	}

	delete(spec, "host")

	return json.Marshal(spec)
}

func (s *Server) RegisterRoutes(routes ...Route) {
	for _, route := range routes {
		s.mux.Handle(fmt.Sprintf("%s %s", route.Method, route.Path), route.Handler)
	}
}
