package httpserver

import (
	"net/http"
	"strings"
)

// BasePath is the prefix of every API route.
const BasePath = "/api/v1"

// methods are checked to tell a wrong method (405) from an unknown path (404).
var methods = []string{
	http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
	http.MethodPatch, http.MethodDelete, http.MethodOptions,
}

// Router registers the routes of all modules under BasePath. It uses the standard
// library router and answers unknown paths and wrong methods in the error format of the API.
type Router struct {
	mux *http.ServeMux
}

// NewRouter creates an empty router.
func NewRouter() *Router {
	return &Router{mux: http.NewServeMux()}
}

// Handle registers a handler for a method and a path relative to BasePath,
// for example Handle(http.MethodGet, "/health", h).
func (rt *Router) Handle(method, path string, h http.Handler) {
	rt.mux.Handle(method+" "+BasePath+path, h)
}

// HandleFunc is Handle for a handler function.
func (rt *Router) HandleFunc(method, path string, h http.HandlerFunc) {
	rt.Handle(method, path, h)
}

// ServeHTTP implements http.Handler.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if _, pattern := rt.mux.Handler(r); pattern != "" {
		rt.mux.ServeHTTP(w, r)
		return
	}

	if allowed := rt.allowedMethods(r); len(allowed) > 0 {
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		WriteError(w, http.StatusMethodNotAllowed, CodeMethodNotAllowed,
			"The method is not allowed for this path.")
		return
	}
	WriteError(w, http.StatusNotFound, CodeNotFound, "The resource does not exist.")
}

// allowedMethods returns the methods that have a route for the path of r.
func (rt *Router) allowedMethods(r *http.Request) []string {
	var allowed []string
	for _, m := range methods {
		probe := r.Clone(r.Context())
		probe.Method = m
		if _, pattern := rt.mux.Handler(probe); pattern != "" {
			allowed = append(allowed, m)
		}
	}
	return allowed
}
