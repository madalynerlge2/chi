package chi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// indexOfPathSegment returns the byte index of the start of a path segment
// in the URL path, or -1 if not found. For example, searching for "legacy"
// in "/api/v1/legacy/42" returns 8 (the index of "legacy").
func indexOfPathSegment(path, segment string) int {
	parts := strings.Split(path, "/")
	offset := 0
	for _, part := range parts {
		if part == segment {
			return offset
		}
		// Account for the "/" separator
		offset += len(part) + 1
	}
	return -1
}

// TestMiddlewarePathRewriteURLParams tests that when a middleware rewrites
// r.URL.Path, subsequent routing correctly matches the rewritten path and
// extracts URL parameters from it.
//
// This is the primary test case from issue #1.
func TestMiddlewarePathRewriteURLParams(t *testing.T) {
	r := NewRouter()

	// Middleware that rewrites the path
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path == "/legacy/123" {
				req.URL.Path = "/users/123"
			}
			next.ServeHTTP(w, req)
		})
	})

	r.Get("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		id := URLParam(req, "id")
		if id != "123" {
			t.Errorf("expected URL param 'id' to be '123', got '%s'", id)
		}
		w.Write([]byte("ok"))
	})

	ts := httptest.NewServer(r)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/legacy/123")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", res.StatusCode)
	}
}

// TestMiddlewarePathRewriteWithSubRouter tests that path rewriting works
// correctly with nested sub-routers mounted via Mount().
//
// This test demonstrates the core bug: when a middleware on the sub-router
// rewrites r.URL.Path, the RouteContext's RoutePath (which was set by the
// mount handler based on the original path) becomes stale. The sub-router's
// routeHTTP then tries to match against the stale RoutePath instead of the
// updated r.URL.Path, causing URL parameters to be lost.
func TestMiddlewarePathRewriteWithSubRouter(t *testing.T) {
	r := NewRouter()

	// Sub-router with a middleware that rewrites the path
	subRouter := NewRouter()
	subRouter.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			// Rewrite /api/v1/legacy/{id} -> /api/v1/users/{id}
			// (rewriting the full r.URL.Path, as a middleware would)
			if idx := indexOfPathSegment(req.URL.Path, "legacy"); idx >= 0 {
				req.URL.Path = req.URL.Path[:idx] + "users" + req.URL.Path[idx+6:]
			}
			next.ServeHTTP(w, req)
		})
	})
	subRouter.Get("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		id := URLParam(req, "id")
		if id != "42" {
			t.Errorf("expected URL param 'id' to be '42', got '%s'", id)
		}
		w.Write([]byte("ok"))
	})

	// Mount the sub-router at /api/v1
	r.Mount("/api/v1", subRouter)

	ts := httptest.NewServer(r)
	defer ts.Close()

	// Request: /api/v1/legacy/42
	// Parent router matches /api/v1/* and dispatches to sub-router
	// Sub-router middleware rewrites /api/v1/legacy/42 -> /api/v1/users/42
	// Sub-router should match /users/{id} with id=42
	res, err := http.Get(ts.URL + "/api/v1/legacy/42")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", res.StatusCode)
	}
}

// TestMiddlewarePathRewriteWildcard tests that path rewriting works with
// wildcard routes.
func TestMiddlewarePathRewriteWildcard(t *testing.T) {
	r := NewRouter()

	// Middleware that rewrites the path
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path == "/old" {
				req.URL.Path = "/new"
			}
			next.ServeHTTP(w, req)
		})
	})

	r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
		w.Write([]byte("wildcard"))
	})

	ts := httptest.NewServer(r)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/old")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", res.StatusCode)
	}
}

// TestNoMiddlewareRewriteBackwardCompat tests that existing middlewares that
// do NOT modify r.URL.Path continue to work correctly.
func TestNoMiddlewareRewriteBackwardCompat(t *testing.T) {
	r := NewRouter()

	// Middleware that does NOT rewrite the path
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			// Just pass through, no path modification
			next.ServeHTTP(w, req)
		})
	})

	r.Get("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		id := URLParam(req, "id")
		if id != "99" {
			t.Errorf("expected URL param 'id' to be '99', got '%s'", id)
		}
		w.Write([]byte("ok"))
	})

	ts := httptest.NewServer(r)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/users/99")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", res.StatusCode)
	}
}

// TestBasicRoutingNoMiddleware tests basic routing without any middleware
// to ensure backward compatibility.
func TestBasicRoutingNoMiddleware(t *testing.T) {
	r := NewRouter()

	r.Get("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		id := URLParam(req, "id")
		if id != "5" {
			t.Errorf("expected URL param 'id' to be '5', got '%s'", id)
		}
		w.Write([]byte("ok"))
	})

	ts := httptest.NewServer(r)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/users/5")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", res.StatusCode)
	}
}

// TestMiddlewarePathRewriteNestedParams tests nested routing with path
// rewrite and multiple parameters.
func TestMiddlewarePathRewriteNestedParams(t *testing.T) {
	r := NewRouter()

	// Middleware that rewrites /v1/foo/bar/baz to /foo/bar/baz
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if len(req.URL.Path) > 4 && req.URL.Path[:4] == "/v1/" {
				req.URL.Path = req.URL.Path[3:] // strip "/v1" -> keep leading "/"
			}
			next.ServeHTTP(w, req)
		})
	})

	r.Get("/users/{id}/posts/{postId}", func(w http.ResponseWriter, req *http.Request) {
		id := URLParam(req, "id")
		postId := URLParam(req, "postId")
		if id != "7" {
			t.Errorf("expected URL param 'id' to be '7', got '%s'", id)
		}
		if postId != "13" {
			t.Errorf("expected URL param 'postId' to be '13', got '%s'", postId)
		}
		w.Write([]byte("ok"))
	})

	ts := httptest.NewServer(r)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/v1/users/7/posts/13")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", res.StatusCode)
	}
}

// TestMiddlewarePathRewriteMountedSubRouter tests the exact scenario from
// the issue: a middleware on a mounted sub-router rewrites r.URL.Path, and
// the sub-router must correctly match and extract URL params from the
// rewritten path.
//
// In this test, the middleware on the sub-router rewrites the path from
// /legacy/{id} to /users/{id}. The sub-router must see the rewritten path,
// not the original RoutePath set by the mount handler.
func TestMiddlewarePathRewriteMountedSubRouter(t *testing.T) {
	r := NewRouter()

	// Sub-router with a middleware that strips a prefix
	subRouter := NewRouter()
	subRouter.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			// Rewrite /mount/prefix/api/users/100 -> /mount/api/users/100
			// (rewriting the full r.URL.Path, as a middleware would)
			if idx := indexOfPathSegment(req.URL.Path, "prefix"); idx >= 0 {
				// Remove the "/prefix" segment
				req.URL.Path = req.URL.Path[:idx-1] + req.URL.Path[idx+6:]
			}
			next.ServeHTTP(w, req)
		})
	})
	subRouter.Get("/api/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		id := URLParam(req, "id")
		if id != "100" {
			t.Errorf("expected URL param 'id' to be '100', got '%s'", id)
		}
		w.Write([]byte("ok"))
	})

	// Mount the sub-router at /mount
	r.Mount("/mount", subRouter)

	ts := httptest.NewServer(r)
	defer ts.Close()

	// Request: /mount/prefix/api/users/100
	// Parent router matches /mount/* and dispatches to sub-router
	// Sub-router middleware rewrites /mount/prefix/api/users/100 -> /mount/api/users/100
	// Sub-router should match /api/users/{id} with id=100
	res, err := http.Get(ts.URL + "/mount/prefix/api/users/100")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", res.StatusCode)
	}
}

// TestSubRouterNoMiddlewareBackwardCompat tests that mounted sub-routers
// without path-rewriting middleware continue to work correctly.
func TestSubRouterNoMiddlewareBackwardCompat(t *testing.T) {
	r := NewRouter()

	subRouter := NewRouter()
	subRouter.Get("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		id := URLParam(req, "id")
		if id != "50" {
			t.Errorf("expected URL param 'id' to be '50', got '%s'", id)
		}
		w.Write([]byte("ok"))
	})
	r.Mount("/api", subRouter)

	ts := httptest.NewServer(r)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/users/50")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", res.StatusCode)
	}
}