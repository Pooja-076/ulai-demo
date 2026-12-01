package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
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

func jsonEq(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("bad json %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestListProducts(t *testing.T) {
	rec := do(newServer(), "GET", "/products", "")
	if rec.Code != 200 {
		t.Fatalf("code %d", rec.Code)
	}
	jsonEq(t, rec.Body.String(), `[{"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 10},
	{"sku": "sku-pear", "name": "Pear", "price_cents": 150, "stock": 0},
	{"sku": "sku-melon", "name": "Melon", "price_cents": 400, "stock": 3}]`)
}

func TestGetProduct(t *testing.T) {
	rec := do(newServer(), "GET", "/products/sku-apple", "")
	if rec.Code != 200 {
		t.Fatalf("code %d", rec.Code)
	}
	jsonEq(t, rec.Body.String(), `{"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 10}`)
}

func TestUnknownProduct(t *testing.T) {
	rec := do(newServer(), "GET", "/products/sku-nothing", "")
	if rec.Code != 404 || rec.Body.Len() != 0 {
		t.Fatalf("code %d body %q", rec.Code, rec.Body.String())
	}
}
