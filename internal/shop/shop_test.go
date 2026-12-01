package shop

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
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

const (
	apple = `{"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 9}`
	pear  = `{"sku": "sku-pear", "name": "Pear", "price_cents": 150, "stock": 0}`
	melon = `{"sku": "sku-melon", "name": "Melon", "price_cents": 400, "stock": 3}`
)

// jsonEq compares two JSON documents by equality.
func jsonEq(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("got is not JSON: %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("bad want: %v", err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Fatalf("body mismatch\n got: %s\nwant: %s", got, want)
	}
}

func TestListProducts(t *testing.T) {
	code, body, _ := do(t, NewHandler(), "GET", "/products", "")
	if code != 200 {
		t.Fatalf("code %d", code)
	}
	jsonEq(t, body, "["+apple+","+pear+","+melon+"]")
}

func TestGetProduct(t *testing.T) {
	code, body, _ := do(t, NewHandler(), "GET", "/products/sku-apple", "")
	if code != 200 {
		t.Fatalf("code %d", code)
	}
	jsonEq(t, body, apple)
}

func TestGetUnknownProductIs404Empty(t *testing.T) {
	code, body, _ := do(t, NewHandler(), "GET", "/products/sku-nothing", "")
	if code != 404 || body != "" {
		t.Fatalf("got %d %q", code, body)
	}
}

func TestHealthz(t *testing.T) {
	code, body, _ := do(t, NewHandler(), "GET", "/healthz", "")
	if code != 200 || body != "" {
		t.Fatalf("got %d %q", code, body)
	}
}

func add(t *testing.T, h http.Handler, cart, sku string, qty int) (int, string) {
	t.Helper()
	code, body, _ := do(t, h, "POST", "/carts/"+cart+"/items", fmt.Sprintf(`{"sku": %q, "quantity": %d}`, sku, qty))
	return code, body
}

func TestAddToCart(t *testing.T) {
	h := NewHandler()
	code, body := add(t, h, "c1", "sku-apple", 2)
	if code != 201 {
		t.Fatalf("code %d", code)
	}
	jsonEq(t, body, `{"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}`)
}

func TestCartKeepsInsertionOrder(t *testing.T) {
	h := NewHandler()
	add(t, h, "c1", "sku-apple", 2)
	code, body := add(t, h, "c1", "sku-melon", 1)
	if code != 201 {
		t.Fatalf("code %d", code)
	}
	jsonEq(t, body, `{"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}, {"sku": "sku-melon", "quantity": 1}], "total_cents": 640}`)
}

func TestSameSkuAddsUp(t *testing.T) {
	h := NewHandler()
	add(t, h, "c1", "sku-apple", 2)
	code, body := add(t, h, "c1", "sku-apple", 1)
	if code != 201 {
		t.Fatalf("code %d", code)
	}
	jsonEq(t, body, `{"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 3}], "total_cents": 360}`)
}

func TestViewCart(t *testing.T) {
	h := NewHandler()
	add(t, h, "c1", "sku-apple", 2)
	code, body, _ := do(t, h, "GET", "/carts/c1", "")
	if code != 200 {
		t.Fatalf("code %d", code)
	}
	jsonEq(t, body, `{"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}`)
}

func TestViewNeverWrittenCartIsEmpty(t *testing.T) {
	code, body, _ := do(t, NewHandler(), "GET", "/carts/c9", "")
	if code != 200 {
		t.Fatalf("code %d", code)
	}
	jsonEq(t, body, `{"cart_id": "c9", "items": [], "total_cents": 0}`)
}

func TestRemoveFromCart(t *testing.T) {
	h := NewHandler()
	add(t, h, "c1", "sku-apple", 2)
	add(t, h, "c1", "sku-melon", 1)
	code, body, _ := do(t, h, "DELETE", "/carts/c1/items/sku-melon", "")
	if code != 200 {
		t.Fatalf("code %d", code)
	}
	jsonEq(t, body, `{"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}`)
}

func TestAddRefusals(t *testing.T) {
	cases := []struct {
		name string
		sku  string
		qty  int
		code int
		err  string
	}{
		{"out of stock", "sku-pear", 1, 409, "out_of_stock"},
		{"more than stock", "sku-apple", 10, 409, "out_of_stock"},
		{"zero quantity", "sku-apple", 0, 400, "invalid_quantity"},
		{"negative quantity", "sku-apple", -1, 400, "invalid_quantity"},
		{"unknown sku", "sku-nothing", 1, 404, "unknown_sku"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := NewHandler()
			_, before, _ := do(t, h, "GET", "/carts/c1", "")
			code, body := add(t, h, "c1", c.sku, c.qty)
			if code != c.code {
				t.Fatalf("code %d, want %d", code, c.code)
			}
			jsonEq(t, body, `{"error": "`+c.err+`"}`)
			_, after, _ := do(t, h, "GET", "/carts/c1", "")
			if before != after {
				t.Fatalf("cart changed: %s -> %s", before, after)
			}
		})
	}
}

func TestAddCountsWhatCartAlreadyHolds(t *testing.T) {
	h := NewHandler()
	add(t, h, "c1", "sku-apple", 6)
	code, body := add(t, h, "c1", "sku-apple", 4)
	if code != 409 {
		t.Fatalf("6+4 > stock 9: code %d body %s", code, body)
	}
}

const ord1 = `{"order_id": "ord-1", "status": "confirmed", "items": [{"sku": "sku-apple", "quantity": 2, "line_cents": 240}], "total_cents": 240}`

func checkout(t *testing.T, h http.Handler, cart string) (int, string) {
	t.Helper()
	code, body, _ := do(t, h, "POST", "/carts/"+cart+"/checkout", "")
	return code, body
}

func TestCheckout(t *testing.T) {
	h := NewHandler()
	add(t, h, "c1", "sku-apple", 2)
	code, body := checkout(t, h, "c1")
	if code != 201 {
		t.Fatalf("code %d", code)
	}
	jsonEq(t, body, ord1)
}

func TestCheckoutLowersStockAndEmptiesCart(t *testing.T) {
	h := NewHandler()
	add(t, h, "c1", "sku-apple", 2)
	_, _, _ = do(t, h, "GET", "/products/sku-apple", "")
	_, body, _ := do(t, h, "GET", "/products/sku-apple", "")
	jsonEq(t, body, apple) // adding to a cart does not lower stock
	checkout(t, h, "c1")
	_, body, _ = do(t, h, "GET", "/products/sku-apple", "")
	jsonEq(t, body, `{"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 7}`)
	_, body, _ = do(t, h, "GET", "/carts/c1", "")
	jsonEq(t, body, `{"cart_id": "c1", "items": [], "total_cents": 0}`)
}

func TestViewOrder(t *testing.T) {
	h := NewHandler()
	add(t, h, "c1", "sku-apple", 2)
	checkout(t, h, "c1")
	code, body, _ := do(t, h, "GET", "/orders/ord-1", "")
	if code != 200 {
		t.Fatalf("code %d", code)
	}
	jsonEq(t, body, ord1)
}

func TestUnknownOrderIs404Empty(t *testing.T) {
	code, body, _ := do(t, NewHandler(), "GET", "/orders/ord-99", "")
	if code != 404 || body != "" {
		t.Fatalf("got %d %q", code, body)
	}
}

func TestCheckoutEmptyCartRefusedAndNoOrderCreated(t *testing.T) {
	h := NewHandler()
	code, body := checkout(t, h, "c9")
	if code != 409 {
		t.Fatalf("code %d", code)
	}
	jsonEq(t, body, `{"error": "empty_cart"}`)
	add(t, h, "c1", "sku-apple", 2)
	code, body = checkout(t, h, "c1")
	if code != 201 {
		t.Fatalf("code %d", code)
	}
	jsonEq(t, body, ord1)
}

func TestOrderIdsCountUp(t *testing.T) {
	h := NewHandler()
	add(t, h, "c1", "sku-apple", 2)
	checkout(t, h, "c1")
	add(t, h, "c2", "sku-melon", 1)
	code, body := checkout(t, h, "c2")
	if code != 201 {
		t.Fatalf("code %d", code)
	}
	var o Order
	json.Unmarshal([]byte(body), &o)
	if o.OrderID != "ord-2" || o.TotalCents != 400 {
		t.Fatalf("got %+v", o)
	}
}

func TestEveryResponseWithBodyIsJSON(t *testing.T) {
	h := NewHandler()
	add(t, h, "c1", "sku-apple", 2)
	reqs := [][3]string{
		{"GET", "/products", ""},
		{"GET", "/products/sku-apple", ""},
		{"GET", "/products/sku-nothing", ""},
		{"GET", "/carts/c1", ""},
		{"POST", "/carts/c1/items", `{"sku": "sku-pear", "quantity": 1}`},
		{"POST", "/carts/c1/items", `not json`},
		{"POST", "/carts/c9/checkout", ""},
		{"GET", "/orders/ord-99", ""},
		{"GET", "/healthz", ""},
		{"GET", "/nowhere", ""},
		{"PUT", "/products", ""},
		{"DELETE", "/healthz", ""},
	}
	for _, r := range reqs {
		code, body, hdr := do(t, h, r[0], r[1], r[2])
		if body != "" && hdr.Get("Content-Type") != "application/json" {
			t.Errorf("%s %s -> %d %q: Content-Type %q", r[0], r[1], code, body, hdr.Get("Content-Type"))
		}
	}
}

func TestCheckoutRefusesWhenStockWentToAnotherOrder(t *testing.T) {
	h := NewHandler()
	add(t, h, "c1", "sku-melon", 3)
	add(t, h, "c2", "sku-melon", 3)
	if code, _ := checkout(t, h, "c1"); code != 201 {
		t.Fatalf("first checkout: %d", code)
	}
	code, body := checkout(t, h, "c2")
	if code != 409 {
		t.Fatalf("second checkout: %d %s", code, body)
	}
	jsonEq(t, body, `{"error": "out_of_stock"}`)
	_, p, _ := do(t, h, "GET", "/products/sku-melon", "")
	jsonEq(t, p, `{"sku": "sku-melon", "name": "Melon", "price_cents": 400, "stock": 0}`)
}
