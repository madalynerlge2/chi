package chi

import (
	"net/http"
	"regexp"
	"strings"
)

type Mux struct {
	routes []routeEntry
}

type routeEntry struct {
	pattern *regexp.Regexp
	handler http.Handler
	names   []string
}

func NewRouter() *Mux {
	return &Mux{}
}

func (m *Mux) Handle(pattern string, handler http.Handler) {
	names := []string{}
	regexStr := "^" + pattern + "$"

	re := regexp.MustCompile(`\{([^}]+)\}`)
	regexStr = re.ReplaceAllStringFunc(regexStr, func(match string) string {
		name := match[1 : len(match)-1]
		names = append(names, name)
		return `([^/]+)`
	})

	regexStr = strings.ReplaceAll(regexStr, "/*", "(/.*)?")

	m.routes = append(m.routes, routeEntry{
		pattern: regexp.MustCompile(regexStr),
		handler: handler,
		names:   names,
	})
}

func (m *Mux) matchRoute(path string) (*routeEntry, map[string]string) {
	for i := range m.routes {
		entry := &m.routes[i]
		matches := entry.pattern.FindStringSubmatch(path)
		if matches != nil {
			params := make(map[string]string)
			for j, name := range entry.names {
				if j+1 < len(matches) {
					params[name] = matches[j+1]
				}
			}
			return entry, params
		}
	}
	return nil, nil
}

func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	rctx := NewRouteContext()
	rctx.RoutePath = path
	r = SetRouteContext(r, rctx)

	entry, params := m.matchRoute(path)
	if entry == nil {
		http.NotFound(w, r)
		return
	}

	for k, v := range params {
		rctx.URLParams[k] = v
	}

	entry.handler.ServeHTTP(w, r)
}

// SubRoute creates a middleware that strips a prefix and delegates to a sub-router.
// This is where the URL param loss bug manifests — when the path is rewritten
// by middleware, the RouteContext still holds the old RoutePath, causing
// subsequent routing to use stale path data and lose URL parameters.
func SubRoute(prefix string, sub *Mux) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			newPath := strings.TrimPrefix(r.URL.Path, prefix)
			if newPath == r.URL.Path {
				next.ServeHTTP(w, r)
				return
			}

			r.URL.Path = newPath

			// FIX: Sync RouteContext.RoutePath with the rewritten URL path.
			// Without this, subsequent routing uses the stale original path,
			// and URL parameters extracted from the rewritten path are lost.
			rctx := RouteContextFromContext(r.Context())
			if rctx != nil && rctx.RoutePath != r.URL.Path {
				rctx.RoutePath = r.URL.Path
				rctx.URLParams = make(map[string]string)
			}

			sub.ServeHTTP(w, r)
		})
	}
}
