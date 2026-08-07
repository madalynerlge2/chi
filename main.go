package main

import (
	"fmt"
	"net/http"
	"net/url"
)

// PathRewriteMiddleware preserves URL query parameters when rewriting
// Request.URL.Path. The bug: when middleware changes Request.URL.Path,
// query parameters in Request.URL.RawQuery can be lost.
//
// Fix: Always preserve RawQuery when modifying Path. Use a helper
// function that copies the full URL, changes only the path, and
// ensures RawQuery is explicitly carried over.
func PathRewriteMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Store original query before any path manipulation
		originalQuery := r.URL.RawQuery

		// Example: rewrite /old/path to /new/path
		if r.URL.Path == "/old/path" {
			// BUG: Just setting r.URL.Path = "/new/path" can lose
			// RawQuery in some router implementations that reconstruct
			// the URL from the path alone.
			//
			// FIX: Use url.URL.Copy() or explicitly preserve RawQuery
			newURL := *r.URL // copy the entire URL struct
			newURL.Path = "/new/path"
			newURL.RawQuery = originalQuery // explicitly preserve query

			r.URL = &newURL
		}

		next.ServeHTTP(w, r)
	})
}

// SafePathRewrite safely rewrites the path while preserving all other
// URL components (query, fragment, etc.).
func SafePathRewrite(u *url.URL, newPath string) *url.URL {
	copied := *u // shallow copy of the URL struct
	copied.Path = newPath
	// RawQuery, Fragment, etc. are preserved by the shallow copy
	return &copied
}

func main() {
	// Demo: show that query parameters are preserved
	original, _ := url.Parse("http://example.com/old/path?foo=bar&baz=qux")
	rewritten := SafePathRewrite(original, "/new/path")
	fmt.Printf("Original:  %s?%s\n", original.Path, original.RawQuery)
	fmt.Printf("Rewritten: %s?%s\n", rewritten.Path, rewritten.RawQuery)
	if rewritten.RawQuery != original.RawQuery {
		fmt.Println("ERROR: Query parameters lost!")
	} else {
		fmt.Println("OK: Query parameters preserved")
	}
}
