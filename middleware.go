package chi

import (
	"net/http"
	"strings"
)

// Middlewares is a list of middleware handler functions
type Middlewares []func(http.Handler) http.Handler

// Chain returns a Middlewares Chain that can be used to wrap a handler.
// The chain is built in reverse order so that the first middleware in the
// slice is the outermost wrapper (runs first).
func Chain(middlewares ...func(http.Handler) http.Handler) Middlewares {
	return Middlewares(middlewares)
}

// Handler wraps the given handler with the middleware chain.
func (mws Middlewares) Handler(h http.Handler) http.Handler {
	if len(mws) == 0 {
		return h
	}
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// HandlerFunc wraps the given handler function with the middleware chain.
func (mws Middlewares) HandlerFunc(h http.HandlerFunc) http.Handler {
	return mws.Handler(http.HandlerFunc(h))
}

// methodNotAllowedHandler returns a 405 handler with the given allowed methods.
func methodNotAllowedHandler(methodsAllowed ...methodTyp) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		allowed := make([]string, 0, len(methodsAllowed))
		for _, m := range methodsAllowed {
			allowed = append(allowed, methodTypString(m))
		}
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// methodTypString converts a methodTyp to its string representation.
func methodTypString(m methodTyp) string {
	for s, mt := range methodMap {
		if mt == m {
			return s
		}
	}
	return ""
}