package chi

import (
	"context"
	"net/http"
)

type ctxKey int

const routeCtxKey ctxKey = iota

// Context holds routing state for a request.
type Context struct {
	RoutePath   string
	RouteMethod string
	URLParams   map[string]string
}

// NewRouteContext creates an empty route context.
func NewRouteContext() *Context {
	return &Context{URLParams: map[string]string{}}
}

// RouteContext returns the chi Context from a request context.
func RouteContext(ctx context.Context) *Context {
	if v := ctx.Value(routeCtxKey); v != nil {
		return v.(*Context)
	}
	return nil
}

// URLParam returns a path parameter by name.
func URLParam(r *http.Request, key string) string {
	if rctx := RouteContext(r.Context()); rctx != nil {
		return rctx.URLParams[key]
	}
	return ""
}

func withRouteContext(r *http.Request, rctx *Context) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), routeCtxKey, rctx))
}
