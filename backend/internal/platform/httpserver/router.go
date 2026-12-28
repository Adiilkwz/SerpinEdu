package httpserver

import (
	"fmt"
	"net/http"
	"strings"
)

const BasePath = "/api/v1"

var methods = []string{
	http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
	http.MethodPatch, http.MethodDelete, http.MethodOptions,
}

type Router struct {
	mux  *http.ServeMux
	auth Authenticator
}

func NewRouter(auth Authenticator) *Router {
	return &Router{mux: http.NewServeMux(), auth: auth}
}

func (rt *Router) Handle(method, path string, access Access, h http.Handler) {
	if err := access.check(rt.auth); err != nil {
		panic(fmt.Sprintf("httpserver: route %s %s: %v", method, path, err))
	}
	rt.mux.Handle(method+" "+BasePath+path, withAccess(rt.auth, access, h))
}

func (rt *Router) HandleFunc(method, path string, access Access, h http.HandlerFunc) {
	rt.Handle(method, path, access, h)
}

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
