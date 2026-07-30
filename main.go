package main

import (
	"fmt"
	"net/http"

	"github.com/madalynerlge2/chi/chi"
)

func main() {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path == "/legacy/123" {
				req.URL.Path = "/users/123"
			}
			next.ServeHTTP(w, req)
		})
	})
	r.Get("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		fmt.Fprintf(w, "id=%s", chi.URLParam(req, "id"))
	})
	fmt.Println("chi demo listening on :8080")
	_ = http.ListenAndServe(":8080", r)
}
