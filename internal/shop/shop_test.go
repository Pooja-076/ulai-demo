package shop

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(t *testing.T, h http.Handler, method, path, body string) (int, string, http.Header) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	b, _ := io.ReadAll(rec.Result().Body)
	return rec.Code, string(b), rec.Result().Header
}

func TestNewHandlerServesHTTP(t *testing.T) {
	h := NewHandler()
	code, _, _ := do(t, h, "GET", "/no-such-route", "")
	if code != 404 {
		t.Fatalf("unknown route: got %d, want 404", code)
	}
}
