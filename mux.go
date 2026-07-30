package chi

import (
	"context"
	"net/http"
	"strings"
)

type Routes interface {
	Routes() []Route
}

type Route interface{}

type Router interface {
	http.Handler
	Routes
	Use(middlewares ...func(http.Handler) http.Handler)
	Get(pattern string, handlerFn http.HandlerFunc)
	Handle(pattern string, handler http.Handler)
	Route(pattern string, fn func(r Router)) Router
	Group(fn func(r Router)) Router
}

type Mux struct {
	middlewares []func(http.Handler) http.Handler
	routes      []routeEntry
}

type routeEntry struct {
	pattern string
	handler http.Handler
}

func NewRouter() *Mux {
	return &Mux{}
}

func (m *Mux) Use(middlewares ...func(http.Handler) http.Handler) {
	m.middlewares = append(m.middlewares, middlewares...)
}

func (m *Mux) Get(pattern string, handlerFn http.HandlerFunc) {
	m.Handle(pattern, handlerFn)
}

func (m *Mux) Handle(pattern string, handler http.Handler) {
	m.routes = append(m.routes, routeEntry{
		pattern: pattern,
		handler: handler,
	})
}

func (m *Mux) Route(pattern string, fn func(r Router)) Router {
	subRouter := NewRouter()
	if fn != nil {
		fn(subRouter)
	}
	m.Handle(pattern, subRouter)
	return subRouter
}

func (m *Mux) Group(fn func(r Router)) Router {
	subRouter := NewRouter()
	if fn != nil {
		fn(subRouter)
	}
	m.Handle("/*", subRouter)
	return subRouter
}

func (m *Mux) Routes() []Route {
	return nil
}

func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rctx := RouteContext(r.Context())
	if rctx == nil {
		rctx = NewRouteContext()
		rctx.RoutePath = r.URL.Path
		r = r.WithContext(context.WithValue(r.Context(), RouteCtxKey, rctx))
	}

	// Chain middlewares
	var handler http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.routeHTTP(w, r)
	})

	for i := len(m.middlewares) - 1; i >= 0; i-- {
		handler = m.middlewares[i](handler)
	}

	handler.ServeHTTP(w, r)
}

func (m *Mux) routeHTTP(w http.ResponseWriter, r *http.Request) {
	rctx := RouteContext(r.Context())
	if rctx != nil {
		// Synchronize RoutePath whenever middleware mutates r.URL.Path
		if rctx.RoutePath != r.URL.Path {
			rctx.RoutePath = r.URL.Path
		}
	}

	currentPath := r.URL.Path
	if rctx != nil && rctx.RoutePath != "" {
		currentPath = rctx.RoutePath
	}

	for _, entry := range m.routes {
		params, ok := matchPattern(entry.pattern, currentPath)
		if ok {
			if rctx != nil {
				for k, v := range params {
					rctx.URLParams.Add(k, v)
				}
			}
			entry.handler.ServeHTTP(w, r)
			return
		}
	}

	http.NotFound(w, r)
}

func matchPattern(pattern, path string) (map[string]string, bool) {
	if pattern == "/*" {
		return nil, true
	}

	patParts := strings.Split(strings.Trim(pattern, "/"), "/")
	pathParts := strings.Split(strings.Trim(path, "/"), "/")

	// Handle wildcards at the end
	if len(patParts) > 0 && patParts[len(patParts)-1] == "*" {
		if len(pathParts) < len(patParts)-1 {
			return nil, false
		}
		params := make(map[string]string)
		for i := 0; i < len(patParts)-1; i++ {
			if strings.HasPrefix(patParts[i], "{") && strings.HasSuffix(patParts[i], "}") {
				paramName := patParts[i][1 : len(patParts[i])-1]
				params[paramName] = pathParts[i]
			} else if patParts[i] != pathParts[i] {
				return nil, false
			}
		}
		return params, true
	}

	if len(patParts) != len(pathParts) {
		return nil, false
	}

	params := make(map[string]string)
	for i := 0; i < len(patParts); i++ {
		if strings.HasPrefix(patParts[i], "{") && strings.HasSuffix(patParts[i], "}") {
			paramName := patParts[i][1 : len(patParts[i])-1]
			params[paramName] = pathParts[i]
		} else if patParts[i] != pathParts[i] {
			return nil, false
		}
	}

	return params, true
}
