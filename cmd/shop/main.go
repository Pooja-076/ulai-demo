// Command shop is an in-memory online shop HTTP service.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
)

type product struct {
	SKU        string `json:"sku"`
	Name       string `json:"name"`
	PriceCents int    `json:"price_cents"`
	Stock      int    `json:"stock"`
}

type shop struct {
	mu       sync.Mutex
	products []*product
	carts    map[string]*cart
	orders   map[string]*order
	nextOrd  int
}

func newShop() *shop {
	return &shop{carts: map[string]*cart{}, orders: map[string]*order{}, nextOrd: 1, products: []*product{
		{SKU: "sku-apple", Name: "Apple", PriceCents: 120, Stock: 10},
		{SKU: "sku-pear", Name: "Pear", PriceCents: 150, Stock: 0},
		{SKU: "sku-melon", Name: "Melon", PriceCents: 400, Stock: 3},
	}}
}

func (s *shop) product(sku string) *product {
	for _, p := range s.products {
		if p.SKU == sku {
			return p
		}
	}
	return nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(b)
}

func empty(w http.ResponseWriter, code int) {
	w.WriteHeader(code)
}

func (s *shop) listProducts(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, 200, s.products)
}

func (s *shop) getProduct(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.product(r.PathValue("sku"))
	if p == nil {
		empty(w, 404)
		return
	}
	writeJSON(w, 200, p)
}

func newServer() http.Handler {
	s := newShop()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { empty(w, 404) })
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { empty(w, 200) })
	mux.HandleFunc("GET /products", s.listProducts)
	mux.HandleFunc("GET /products/{sku}", s.getProduct)
	mux.HandleFunc("POST /carts/{cart_id}/items", s.addItem)
	mux.HandleFunc("GET /carts/{cart_id}", s.viewCart)
	mux.HandleFunc("DELETE /carts/{cart_id}/items/{sku}", s.removeItem)
	mux.HandleFunc("POST /carts/{cart_id}/checkout", s.checkout)
	mux.HandleFunc("GET /orders/{order_id}", s.getOrder)
	return mux
}

// listenAddr returns the address to listen on: PORT, default 9200.
func listenAddr(getenv func(string) string) string {
	port := getenv("PORT")
	if port == "" {
		port = "9200"
	}
	return ":" + port
}

func main() {
	log.Fatal(http.ListenAndServe(listenAddr(os.Getenv), newServer()))
}
