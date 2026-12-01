// Package shop implements the in-memory online shop HTTP service.
package shop

import (
	"encoding/json"
	"fmt"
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

// CartItem is one line of a cart.
type CartItem struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

// Cart is the JSON view of a cart.
type Cart struct {
	CartID     string     `json:"cart_id"`
	Items      []CartItem `json:"items"`
	TotalCents int        `json:"total_cents"`
}

// OrderItem is one line of an order.
type OrderItem struct {
	SKU       string `json:"sku"`
	Quantity  int    `json:"quantity"`
	LineCents int    `json:"line_cents"`
}

// Order is a confirmed order.
type Order struct {
	OrderID    string      `json:"order_id"`
	Status     string      `json:"status"`
	Items      []OrderItem `json:"items"`
	TotalCents int         `json:"total_cents"`
}

type errBody struct {
	Error string `json:"error"`
}

type server struct {
	mu       sync.Mutex
	products []*Product
	carts    map[string][]CartItem
	orders   []Order
}

// NewHandler returns the shop's HTTP handler with a fresh initial state.
func NewHandler() http.Handler {
	s := &server{
		products: []*Product{
			{SKU: "sku-apple", Name: "Apple", PriceCents: 120, Stock: 9},
			{SKU: "sku-pear", Name: "Pear", PriceCents: 150, Stock: 0},
			{SKU: "sku-melon", Name: "Melon", PriceCents: 400, Stock: 3},
		},
		carts: map[string][]CartItem{},
	}
	mux := http.NewServeMux()
	// Anything not routed below answers 404 with an empty body, so no
	// response carries a non-JSON body.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /products", s.listProducts)
	mux.HandleFunc("GET /products/{sku}", s.getProduct)
	mux.HandleFunc("POST /carts/{id}/items", s.addItem)
	mux.HandleFunc("POST /carts/{id}/checkout", s.checkout)
	mux.HandleFunc("GET /orders/{id}", s.viewOrder)
	mux.HandleFunc("GET /carts/{id}", s.viewCart)
	mux.HandleFunc("DELETE /carts/{id}/items/{sku}", s.removeItem)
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

// cartView builds the JSON view of a cart. Caller holds s.mu.
func (s *server) cartView(id string) Cart {
	items := append([]CartItem{}, s.carts[id]...)
	total := 0
	for _, it := range items {
		total += s.find(it.SKU).PriceCents * it.Quantity
	}
	return Cart{CartID: id, Items: items, TotalCents: total}
}

func (s *server) addItem(w http.ResponseWriter, r *http.Request) {
	var req CartItem
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errBody{"invalid_quantity"})
		return
	}
	if req.Quantity <= 0 {
		writeJSON(w, http.StatusBadRequest, errBody{"invalid_quantity"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.find(req.SKU)
	if p == nil {
		writeJSON(w, http.StatusNotFound, errBody{"unknown_sku"})
		return
	}
	id := r.PathValue("id")
	items := s.carts[id]
	held := 0
	for _, it := range items {
		if it.SKU == req.SKU {
			held = it.Quantity
		}
	}
	if held+req.Quantity > p.Stock {
		writeJSON(w, http.StatusConflict, errBody{"out_of_stock"})
		return
	}
	merged := false
	for i := range items {
		if items[i].SKU == req.SKU {
			items[i].Quantity += req.Quantity
			merged = true
			break
		}
	}
	if !merged {
		items = append(items, req)
	}
	s.carts[id] = items
	writeJSON(w, http.StatusCreated, s.cartView(id))
}

func (s *server) viewCart(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.cartView(r.PathValue("id")))
}

func (s *server) removeItem(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, sku := r.PathValue("id"), r.PathValue("sku")
	kept := []CartItem{}
	for _, it := range s.carts[id] {
		if it.SKU != sku {
			kept = append(kept, it)
		}
	}
	s.carts[id] = kept
	writeJSON(w, http.StatusOK, s.cartView(id))
}

func (s *server) checkout(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	if len(s.carts[id]) == 0 {
		writeJSON(w, http.StatusConflict, errBody{"empty_cart"})
		return
	}
	for _, it := range s.carts[id] {
		if it.Quantity > s.find(it.SKU).Stock {
			writeJSON(w, http.StatusConflict, errBody{"out_of_stock"})
			return
		}
	}
	order := Order{
		OrderID: fmt.Sprintf("ord-%d", len(s.orders)+1),
		Status:  "confirmed",
		Items:   []OrderItem{},
	}
	for _, it := range s.carts[id] {
		p := s.find(it.SKU)
		p.Stock -= it.Quantity
		line := p.PriceCents * it.Quantity
		order.Items = append(order.Items, OrderItem{SKU: it.SKU, Quantity: it.Quantity, LineCents: line})
		order.TotalCents += line
	}
	s.orders = append(s.orders, order)
	s.carts[id] = []CartItem{}
	writeJSON(w, http.StatusCreated, order)
}

func (s *server) viewOrder(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	for _, o := range s.orders {
		if o.OrderID == id {
			writeJSON(w, http.StatusOK, o)
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
}
