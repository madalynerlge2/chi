package main

import (
	"context"
	"net/http"
)

var RouteCtxKey = &struct{ name string }{"RouteContext"}

type Context struct {
	Routes           Routes
	RoutePath        string
	RouteMethod      string
	RouteParams      RouteParams
	URLParams        RouteParams
	methodNotAllowed bool
}

func NewRouteContext() *Context {
	return &Context{}
}

func RouteContext(ctx context.Context) *Context {
	if rctx, ok := ctx.Value(RouteCtxKey).(*Context); ok {
		return rctx
	}
	return nil
}

func URLParam(r *http.Request, key string) string {
	if rctx := RouteContext(r.Context()); rctx != nil {
		return rctx.URLParams.Get(key)
	}
	return ""
}

type RouteParams struct {
	Keys   []string
	Values []string
}

func (s *RouteParams) Add(key, value string) {
	s.Keys = append(s.Keys, key)
	s.Values = append(s.Values, value)
}

func (s *RouteParams) Get(key string) string {
	for i := len(s.Keys) - 1; i >= 0; i-- {
		if s.Keys[i] == key {
			return s.Values[i]
		}
	}
	return ""
}

type Routes interface {
	Routes() []Route
	Middlewares() Middlewares
	Match(rctx *Context, method, path string) bool
}

type Route interface{}
type Middlewares []func(http.Handler) http.Handler
