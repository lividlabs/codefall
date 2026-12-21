// Package httpx is a shared presentation module: what the HTTP handlers of every component share.
package httpx

import "net/http"

// Handle adapts a handler that returns an error to net/http.
func Handle(handler func(http.ResponseWriter, *http.Request) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := handler(w, r); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
}
