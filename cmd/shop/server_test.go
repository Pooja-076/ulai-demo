package main

import (
	"encoding/json"
	"fmt"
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

func add(h http.Handler, cart, sku string, qty int) *httptest.ResponseRecorder {
	return do(h, "POST", "/carts/"+cart+"/items", fmt.Sprintf(`{"sku": %q, "quantity": %d}`, sku, qty))
}

func expect(t *testing.T, rec *httptest.ResponseRecorder, code int, body string) {
	t.Helper()
	if rec.Code != code {
		t.Fatalf("code %d want %d (body %s)", rec.Code, code, rec.Body.String())
	}
	jsonEq(t, rec.Body.String(), body)
}

func TestAddToCart(t *testing.T) {
	h := newServer()
	expect(t, add(h, "c1", "sku-apple", 2), 201, `{"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}`)
}

func TestCartKeepsInsertionOrder(t *testing.T) {
	h := newServer()
	add(h, "c1", "sku-apple", 2)
	expect(t, add(h, "c1", "sku-melon", 1), 201, `{"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}, {"sku": "sku-melon", "quantity": 1}], "total_cents": 640}`)
}

func TestSameSkuAddsUp(t *testing.T) {
	h := newServer()
	add(h, "c1", "sku-apple", 2)
	add(h, "c1", "sku-melon", 1)
	expect(t, add(h, "c1", "sku-apple", 1), 201, `{"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 3}, {"sku": "sku-melon", "quantity": 1}], "total_cents": 760}`)
}

func TestViewCart(t *testing.T) {
	h := newServer()
	add(h, "c1", "sku-apple", 2)
	expect(t, do(h, "GET", "/carts/c1", ""), 200, `{"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}`)
}

func TestNeverWrittenCartIsEmpty(t *testing.T) {
	expect(t, do(newServer(), "GET", "/carts/c9", ""), 200, `{"cart_id": "c9", "items": [], "total_cents": 0}`)
}

func TestRemoveFromCart(t *testing.T) {
	h := newServer()
	add(h, "c1", "sku-apple", 2)
	add(h, "c1", "sku-melon", 1)
	expect(t, do(h, "DELETE", "/carts/c1/items/sku-melon", ""), 200, `{"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}`)
	expect(t, do(h, "GET", "/carts/c1", ""), 200, `{"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}`)
}

func TestAddOutOfStock(t *testing.T) {
	h := newServer()
	add(h, "c1", "sku-apple", 2)
	expect(t, add(h, "c1", "sku-pear", 1), 409, `{"error": "out_of_stock"}`)
	expect(t, do(h, "GET", "/carts/c1", ""), 200, `{"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}`)
}

func TestAddMoreThanStock(t *testing.T) {
	h := newServer()
	expect(t, add(h, "c1", "sku-apple", 11), 409, `{"error": "out_of_stock"}`)
	add(h, "c1", "sku-apple", 6)
	expect(t, add(h, "c1", "sku-apple", 5), 409, `{"error": "out_of_stock"}`)
	expect(t, add(h, "c1", "sku-apple", 4), 201, `{"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 10}], "total_cents": 1200}`)
}

func TestInvalidQuantity(t *testing.T) {
	h := newServer()
	expect(t, add(h, "c1", "sku-apple", 0), 400, `{"error": "invalid_quantity"}`)
	expect(t, add(h, "c1", "sku-apple", -1), 400, `{"error": "invalid_quantity"}`)
}

func TestUnknownSkuInCart(t *testing.T) {
	expect(t, add(newServer(), "c1", "sku-nothing", 1), 404, `{"error": "unknown_sku"}`)
}

const ord1 = `{"order_id": "ord-1", "status": "confirmed", "items": [{"sku": "sku-apple", "quantity": 2, "line_cents": 240}], "total_cents": 240}`

func checkout(h http.Handler, cart string) *httptest.ResponseRecorder {
	return do(h, "POST", "/carts/"+cart+"/checkout", "")
}

func TestCheckout(t *testing.T) {
	h := newServer()
	add(h, "c1", "sku-apple", 2)
	expect(t, checkout(h, "c1"), 201, ord1)
}

func TestCheckoutLowersStockAndEmptiesCart(t *testing.T) {
	h := newServer()
	add(h, "c1", "sku-apple", 2)
	checkout(h, "c1")
	expect(t, do(h, "GET", "/products/sku-apple", ""), 200, `{"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 8}`)
	expect(t, do(h, "GET", "/carts/c1", ""), 200, `{"cart_id": "c1", "items": [], "total_cents": 0}`)
}

func TestViewOrder(t *testing.T) {
	h := newServer()
	add(h, "c1", "sku-apple", 2)
	checkout(h, "c1")
	expect(t, do(h, "GET", "/orders/ord-1", ""), 200, ord1)
}

func TestOrderIDsCountUp(t *testing.T) {
	h := newServer()
	add(h, "c1", "sku-apple", 2)
	checkout(h, "c1")
	add(h, "c2", "sku-melon", 1)
	rec := checkout(h, "c2")
	expect(t, rec, 201, `{"order_id": "ord-2", "status": "confirmed", "items": [{"sku": "sku-melon", "quantity": 1, "line_cents": 400}], "total_cents": 400}`)
}

func TestCheckoutEmptyCart(t *testing.T) {
	h := newServer()
	expect(t, checkout(h, "c9"), 409, `{"error": "empty_cart"}`)
	if rec := do(h, "GET", "/orders/ord-1", ""); rec.Code != 404 || rec.Body.Len() != 0 {
		t.Fatalf("order created: %d %q", rec.Code, rec.Body.String())
	}
	// a rejected checkout must not consume an order id
	add(h, "c1", "sku-apple", 2)
	expect(t, checkout(h, "c1"), 201, ord1)
}

func TestUnknownOrder(t *testing.T) {
	rec := do(newServer(), "GET", "/orders/ord-99", "")
	if rec.Code != 404 || rec.Body.Len() != 0 {
		t.Fatalf("code %d body %q", rec.Code, rec.Body.String())
	}
}
