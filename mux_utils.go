package chi

import (
	"net/http"
)

// Router interface for chi's Mux
type Router interface {
	http.Handler

	// Use appends a middleware handler to the Mux middleware stack.
	Use(middlewares ...func(http.Handler) http.Handler)

	// Handle adds the route `pattern` that matches any http method to
	// execute the `handler` http.Handler.
	Handle(pattern string, handler http.Handler)

	// HandleFunc adds the route `pattern` that matches any http method to
	// execute the `handlerFn` http.HandlerFunc.
	HandleFunc(pattern string, handlerFn http.HandlerFunc)

	// Method adds the route `pattern` that matches `method` http method to
	// execute the `handler` http.Handler.
	Method(method, pattern string, handler http.Handler)

	// MethodFunc adds the route `pattern` that matches `method` http method to
	// execute the `handlerFn` http.HandlerFunc.
	MethodFunc(method, pattern string, handlerFn http.HandlerFunc)

	// Connect adds the route `pattern` that matches a CONNECT http method to
	// execute the `handlerFn` http.HandlerFunc.
	Connect(pattern string, handlerFn http.HandlerFunc)

	// Delete adds the route `pattern` that matches a DELETE http method to
	// execute the `handlerFn` http.HandlerFunc.
	Delete(pattern string, handlerFn http.HandlerFunc)

	// Get adds the route `pattern` that matches a GET http method to
	// execute the `handlerFn` http.HandlerFunc.
	Get(pattern string, handlerFn http.HandlerFunc)

	// Head adds the route `pattern` that matches a HEAD http method to
	// execute the `handlerFn` http.HandlerFunc.
	Head(pattern string, handlerFn http.HandlerFunc)

	// Options adds the route `pattern` that matches an OPTIONS http method to
	// execute the `handlerFn` http.HandlerFunc.
	Options(pattern string, handlerFn http.HandlerFunc)

	// Patch adds the route `pattern` that matches a PATCH http method to
	// execute the `handlerFn` http.HandlerFunc.
	Patch(pattern string, handlerFn http.HandlerFunc)

	// Post adds the route `pattern` that matches a POST http method to
	// execute the `handlerFn` http.HandlerFunc.
	Post(pattern string, handlerFn http.HandlerFunc)

	// Put adds the route `pattern` that matches a PUT http method to
	// execute the `handlerFn` http.HandlerFunc.
	Put(pattern string, handlerFn http.HandlerFunc)

	// Trace adds the route `pattern` that matches a TRACE http method to
	// execute the `handlerFn` http.HandlerFunc.
	Trace(pattern string, handlerFn http.HandlerFunc)

	// NotFound sets a custom http.HandlerFunc for routing paths that could
	// not be found.
	NotFound(handlerFn http.HandlerFunc)

	// MethodNotAllowed sets a custom http.HandlerFunc for routing paths where
	// the method is unresolved.
	MethodNotAllowed(handlerFn http.HandlerFunc)

	// With adds inline middlewares for an endpoint handler.
	With(middlewares ...func(http.Handler) http.Handler) Router

	// Group creates a new inline-Mux with a copy of middleware stack.
	Group(fn func(r Router)) Router

	// Route creates a new Mux and mounts it along the `pattern` as a subrouter.
	Route(pattern string, fn func(r Router)) Router

	// Mount attaches another http.Handler or chi Router as a subrouter along a routing
	// path.
	Mount(pattern string, handler http.Handler)

	// Routes returns a slice of routing information from the tree.
	Routes() []Route

	// Middlewares returns a slice of middleware handler functions.
	Middlewares() Middlewares

	// Match searches the routing tree for a handler that matches the method/path.
	Match(rctx *Context, method, path string) bool

	// Find searches the routing tree for the pattern that matches
	// the method/path.
	Find(rctx *Context, method, path string) string
}

// Routes interface for routers that can expose their routes
type Routes interface {
	Routes() []Route
}

// Route information
type Route struct {
	Pattern string
	Handler http.Handler
}

// WalkFunc is a function that walks the routing tree
type WalkFunc func(method string, route string, handler http.Handler, middlewares ...func(http.Handler) http.Handler) error

// NewRouter returns a new Mux object that implements the Router interface.
func NewRouter() *Mux {
	return NewMux()
}