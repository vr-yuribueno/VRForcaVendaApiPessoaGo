package http

import (
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/config"
	logger "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/logger"
	"net/http"
	"sort"
	"time"
)

type Server struct {
	router *Router
	config *config.ServerConfig
	logger logger.Logger
}

func NewServer(router *Router, config *config.ServerConfig, logger logger.Logger) *Server {
	return &Server{
		router: router,
		config: config,
		logger: logger,
	}
}

func (s *Server) Start() {
	s.logAllRoutes()

	s.logger.LogInfo("Server starting on %s", s.config.Address())

	handler := s.applyMiddlewares(s.router)

	server := &http.Server{
		Addr:    s.config.Address(),
		Handler: handler,
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		s.logger.LogError("Failed to start server", err)
	}
}

func (s *Server) applyMiddlewares(next http.Handler) http.Handler {
	timeout := 30 * time.Second

	handler := LoggingMiddleware(
		RecoveryMiddleware(
			CORSMiddleware(
				TimeoutMiddleware(timeout)(next),
			),
		),
	)

	return handler
}

func (s *Server) logAllRoutes() {
	routes := s.router.GetRoutes()

	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Path != routes[j].Path {
			return routes[i].Path < routes[j].Path
		}
		return routes[i].Method < routes[j].Method
	})

	s.logger.LogInfo("Registered routes:")
	for _, route := range routes {
		if route.Method == "" {
			s.logger.LogInfo("ANY %s", route.Path)
		} else {
			s.logger.LogInfo("%s %s", route.Method, route.Path)
		}
	}
}
