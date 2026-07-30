package chi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// RewritePath safely updates both the Request URL Path and the chi routing context.
// This prevents URL parameter loss when middleware forcibly overwrites Request.URL.Path.
func RewritePath(r *http.Request, newPath string) {
	r.URL.Path = newPath
	if rctx := chi.RouteContext(r.Context()); rctx != nil {
		rctx.RoutePath = newPath
	}
}
