package chi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/madalynerlge2/chi"
)

func TestMiddlewarePathRewriteURLParams(t *testing.T) {
	r := chi.NewRouter()

	// Middleware that rewrites the path from /legacy/123 to /users/123
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path == "/legacy/123" {
				req.URL.Path = "/users/123"
			}
			next.ServeHTTP(w, req)
		})
	})

	r.Get("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		id := chi.URLParam(req, "id")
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
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", res.StatusCode)
	}
}
