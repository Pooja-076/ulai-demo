package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestServerHandlerExists(t *testing.T) {
	h := newServer()
	if rec := do(h, "GET", "/nope", ""); rec.Code != 404 {
		t.Fatalf("want 404 for unrouted path, got %d", rec.Code)
	}
}
