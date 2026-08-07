package chi

import (
	"context"
	"net/http"
)

type contextKey int

const routeCtxKey contextKey = 0

type RouteContext struct {
	RoutePath string
	URLParams map[string]string
}

func NewRouteContext() *RouteContext {
	return &RouteContext{
		URLParams: make(map[string]string),
	}
}

func RouteContextFromContext(ctx context.Context) *RouteContext {
	rctx, _ := ctx.Value(routeCtxKey).(*RouteContext)
	return rctx
}

func SetRouteContext(r *http.Request, rctx *RouteContext) *http.Request {
	ctx := context.WithValue(r.Context(), routeCtxKey, rctx)
	return r.WithContext(ctx)
}

func URLParam(r *http.Request, key string) string {
	rctx := RouteContextFromContext(r.Context())
	if rctx == nil {
		return ""
	}
	return rctx.URLParams[key]
}
