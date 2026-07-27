package main

import (
	"context"
	"net/http"
	"strings"
)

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

func (m *Mux) Get(pattern string, handlerFunc http.HandlerFunc) {
	m.routes = append(m.routes, routeEntry{pattern: pattern, handler: handlerFunc})
}

func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rctx := RouteContext(r.Context())
	if rctx == nil {
		rctx = NewRouteContext()
		r = r.WithContext(context.WithValue(r.Context(), RouteCtxKey, rctx))
	}

	// Resync RoutePath if URL.Path has been mutated by middleware
	if rctx.RoutePath != r.URL.Path {
		rctx.RoutePath = r.URL.Path
	}

	var handler http.Handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		rctx := RouteContext(req.Context())
		
		// Resync RoutePath again before route matching in case middleware mutated req.URL.Path
		if rctx != nil && rctx.RoutePath != req.URL.Path {
			rctx.RoutePath = req.URL.Path
		}

		path := req.URL.Path
		for _, entry := range m.routes {
			if params, ok := matchPattern(entry.pattern, path); ok {
				for k, v := range params {
					rctx.URLParams.Add(k, v)
				}
				entry.handler.ServeHTTP(w, req)
				return
			}
		}
		http.NotFound(w, req)
	})

	// Chain middlewares in reverse
	for i := len(m.middlewares) - 1; i >= 0; i-- {
		handler = m.middlewares[i](handler)
	}

	handler.ServeHTTP(w, r)
}

func matchPattern(pattern, path string) (map[string]string, bool) {
	pSegments := strings.Split(strings.Trim(pattern, "/"), "/")
	uSegments := strings.Split(strings.Trim(path, "/"), "/")

	if len(pSegments) != len(uSegments) {
		return nil, false
	}

	params := make(map[string]string)
	for i := 0; i < len(pSegments); i++ {
		p := pSegments[i]
		u := uSegments[i]

		if strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}") {
			paramName := p[1 : len(p)-1]
			params[paramName] = u
		} else if p != u {
			return nil, false
		}
	}
	return params, true
}
