package chi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMiddlewarePathRewriteURLParams(t *testing.T) {
	r := NewRouter()

	// Middleware rewrites path before routing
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
			t.Errorf("expected URL param 'id' to be '123', got %q", id)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	req := httptest.NewRequest(http.MethodGet, "/legacy/123", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%q", rec.Code, rec.Body.String())
	}
	body, _ := io.ReadAll(rec.Result().Body)
	if string(body) != "ok" {
		t.Fatalf("body %q", body)
	}
}

func TestNestedWildcardAfterRewrite(t *testing.T) {
	r := NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path == "/old/docs/a/b" {
				req.URL.Path = "/files/a/b"
			}
			next.ServeHTTP(w, req)
		})
	})
	r.Get("/files/*", func(w http.ResponseWriter, req *http.Request) {
		rest := URLParam(req, "*")
		if rest != "a/b" {
			t.Errorf("expected *, got %q", rest)
		}
		w.WriteHeader(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/old/docs/a/b", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code %d", rec.Code)
	}
}

func TestNoRewriteStillWorks(t *testing.T) {
	r := NewRouter()
	r.Get("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		if URLParam(req, "id") != "9" {
			t.Errorf("id=%q", URLParam(req, "id"))
		}
		w.WriteHeader(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/users/9", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code %d", rec.Code)
	}
}
