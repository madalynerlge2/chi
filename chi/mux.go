package chi

import (
	"net/http"
	"strings"
)

// Mux is a lightweight chi-like router.
type Mux struct {
	middlewares []func(http.Handler) http.Handler
	routes      []route
	notFound    http.Handler
}

type route struct {
	method  string
	pattern string
	handler http.Handler
}

// NewRouter creates a new Mux.
func NewRouter() *Mux {
	return &Mux{
		notFound: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.NotFound(w, r)
		}),
	}
}

// Use appends middleware.
func (m *Mux) Use(mw func(http.Handler) http.Handler) {
	m.middlewares = append(m.middlewares, mw)
}

// Get registers a GET route.
func (m *Mux) Get(pattern string, h http.HandlerFunc) {
	m.routes = append(m.routes, route{method: http.MethodGet, pattern: pattern, handler: h})
}

// Handle registers a route for any method.
func (m *Mux) Handle(pattern string, h http.Handler) {
	m.routes = append(m.routes, route{method: "", pattern: pattern, handler: h})
}

// ServeHTTP implements http.Handler.
func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rctx := RouteContext(r.Context())
	if rctx == nil {
		rctx = NewRouteContext()
		r = withRouteContext(r, rctx)
	}
	// Initialize RoutePath from the request path on first entry.
	if rctx.RoutePath == "" {
		rctx.RoutePath = r.URL.Path
	}

	h := http.Handler(http.HandlerFunc(m.routeHTTP))
	// apply middleware in reverse so first Use runs first
	for i := len(m.middlewares) - 1; i >= 0; i-- {
		h = m.middlewares[i](h)
	}
	h.ServeHTTP(w, r)
}

func (m *Mux) routeHTTP(w http.ResponseWriter, r *http.Request) {
	rctx := RouteContext(r.Context())
	if rctx == nil {
		rctx = NewRouteContext()
		r = withRouteContext(r, rctx)
	}

	// CRITICAL FIX: if middleware rewrote r.URL.Path, resync RoutePath so
	// matching and URLParam extraction use the updated path.
	if r.URL.Path != rctx.RoutePath {
		rctx.RoutePath = r.URL.Path
		// clear stale params from the pre-rewrite path
		rctx.URLParams = map[string]string{}
	}

	path := rctx.RoutePath
	if path == "" {
		path = r.URL.Path
	}
	method := r.Method

	for _, rt := range m.routes {
		if rt.method != "" && rt.method != method {
			continue
		}
		params, ok := match(rt.pattern, path)
		if !ok {
			continue
		}
		for k, v := range params {
			rctx.URLParams[k] = v
		}
		rt.handler.ServeHTTP(w, r)
		return
	}
	m.notFound.ServeHTTP(w, r)
}

// match supports patterns like /users/{id} and /files/*
func match(pattern, path string) (map[string]string, bool) {
	pp := splitPath(pattern)
	ap := splitPath(path)
	params := map[string]string{}

	i, j := 0, 0
	for i < len(pp) {
		if j >= len(ap) {
			// allow trailing optional nothing
			return nil, false
		}
		seg := pp[i]
		if seg == "*" {
			params["*"] = strings.Join(ap[j:], "/")
			return params, true
		}
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			key := seg[1 : len(seg)-1]
			params[key] = ap[j]
			i++
			j++
			continue
		}
		if seg != ap[j] {
			return nil, false
		}
		i++
		j++
	}
	if j != len(ap) {
		return nil, false
	}
	return params, true
}

func splitPath(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}
