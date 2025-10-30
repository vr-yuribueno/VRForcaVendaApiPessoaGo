package http

import (
	"net/http"
	"sort"
	"sync"

	logger "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/infra/logger"
)

type Route struct {
	Method string
	Path   string
}

type Router struct {
	mux           *http.ServeMux
	routes        []Route
	mu            sync.RWMutex
	logger        logger.Logger
	logIndividual bool
}

func NewRouter(logger logger.Logger, logIndividual bool) *Router {
	return &Router{
		mux:           http.NewServeMux(),
		routes:        make([]Route, 0),
		logger:        logger,
		logIndividual: logIndividual,
	}
}

func (r *Router) Handle(pattern string, handler http.Handler) {
	r.mu.Lock()
	defer r.mu.Unlock()

	method, path := extractMethodAndPath(pattern)
	r.routes = append(r.routes, Route{Method: method, Path: path})

	if r.logIndividual {
		r.logger.LogInfo("   " + method + " " + path)
	}

	r.mux.Handle(pattern, handler)
}

func (r *Router) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	r.mu.Lock()
	defer r.mu.Unlock()

	method, path := extractMethodAndPath(pattern)
	r.routes = append(r.routes, Route{Method: method, Path: path})

	if r.logIndividual {
		r.logger.LogInfo(method + " " + path)
	}

	r.mux.HandleFunc(pattern, handler)
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mux.ServeHTTP(w, req)
}

func (r *Router) GetRoutes() []Route {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]Route{}, r.routes...)
}

func (r *Router) GetSortedRoutes() []Route {
	r.mu.RLock()
	defer r.mu.RUnlock()

	routes := append([]Route{}, r.routes...)

	sort.Slice(routes, func(i, j int) bool {
		return routes[i].Path < routes[j].Path
	})

	return routes
}

func extractMethodAndPath(pattern string) (string, string) {
	for _, method := range []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS", "HEAD"} {
		if len(pattern) > len(method) && pattern[:len(method)] == method {
			return method, pattern[len(method)+1:]
		}
	}
	return "ANY", pattern
}
