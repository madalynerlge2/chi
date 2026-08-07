package chi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestURLParamAfterPathRewrite(t *testing.T) {
	// Sub-router handles /api/users/{id}
	sub := NewRouter()
	sub.Handle("/users/{id}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := URLParam(r, "id")
		if id == "" {
			t.Error("URLParam('id') returned empty string after path rewrite — BUG REPRODUCED")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(id))
	}))

	// Main router: /api prefix stripped by SubRoute middleware
	main := NewRouter()
	main.Handle("/api/*", SubRoute("/api", sub)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("fallback handler called — routing failed")
		w.WriteHeader(http.StatusNotFound)
	})))

	// Test 1: URL param after path rewrite
	req := httptest.NewRequest("GET", "/api/users/42", nil)
	rec := httptest.NewRecorder()
	main.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "42" {
		t.Errorf("expected '42', got '%s'", rec.Body.String())
	}

	// Test 2: No regression for non-rewritten routes
	direct := NewRouter()
	direct.Handle("/hello/{name}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := URLParam(r, "name")
		if name == "" {
			t.Error("URLParam lost on direct route — REGRESSION")
			return
		}
		w.Write([]byte(name))
	}))

	req2 := httptest.NewRequest("GET", "/hello/world", nil)
	rec2 := httptest.NewRecorder()
	direct.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Errorf("direct route: expected 200, got %d", rec2.Code)
	}
	if rec2.Body.String() != "world" {
		t.Errorf("direct route: expected 'world', got '%s'", rec2.Body.String())
	}
}

func TestNestedPathRewrite(t *testing.T) {
	// Deepest sub: /v1/users/{id}
	deep := NewRouter()
	deep.Handle("/users/{id}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := URLParam(r, "id")
		w.Write([]byte(id))
	}))

	// Mid sub: /v1 prefix, delegates to deep
	mid := NewRouter()
	mid.Handle("/v1/*", SubRoute("/v1", deep)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})))

	// Main: /api prefix, delegates to mid
	main := NewRouter()
	main.Handle("/api/*", SubRoute("/api", mid)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})))

	req := httptest.NewRequest("GET", "/api/v1/users/99", nil)
	rec := httptest.NewRecorder()
	main.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("nested rewrite: expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "99" {
		t.Errorf("nested rewrite: expected '99', got '%s'", rec.Body.String())
	}
}

func BenchmarkServeHTTP(b *testing.B) {
	sub := NewRouter()
	sub.Handle("/users/{id}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	main := NewRouter()
	main.Handle("/api/*", SubRoute("/api", sub)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})))

	req := httptest.NewRequest("GET", "/api/users/42", nil)
	rec := httptest.NewRecorder()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		main.ServeHTTP(rec, req)
	}
}
