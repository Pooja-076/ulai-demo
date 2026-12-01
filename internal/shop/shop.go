// Package shop implements the in-memory online shop HTTP service.
package shop

import "net/http"

// NewHandler returns the shop's HTTP handler with a fresh initial state.
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	return mux
}
