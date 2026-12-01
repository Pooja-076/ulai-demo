// Package shop implements the in-memory online shop HTTP service.
package shop

import (
	"encoding/json"
	"net/http"
	"sync"
)

// Product is a catalog entry.
type Product struct {
	SKU        string `json:"sku"`
	Name       string `json:"name"`
	PriceCents int    `json:"price_cents"`
	Stock      int    `json:"stock"`
}

type server struct {
	mu       sync.Mutex
	products []*Product
}

// NewHandler returns the shop's HTTP handler with a fresh initial state.
func NewHandler() http.Handler {
	s := &server{
		products: []*Product{
			{SKU: "sku-apple", Name: "Apple", PriceCents: 120, Stock: 9},
			{SKU: "sku-pear", Name: "Pear", PriceCents: 150, Stock: 0},
			{SKU: "sku-melon", Name: "Melon", PriceCents: 400, Stock: 3},
		},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /products", s.listProducts)
	mux.HandleFunc("GET /products/{sku}", s.getProduct)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(b)
}

func (s *server) find(sku string) *Product {
	for _, p := range s.products {
		if p.SKU == sku {
			return p
		}
	}
	return nil
}

func (s *server) healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (s *server) listProducts(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.products)
}

func (s *server) getProduct(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.find(r.PathValue("sku"))
	if p == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, p)
}
