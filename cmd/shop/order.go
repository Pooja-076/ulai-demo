package main

import (
	"fmt"
	"net/http"
)

type orderLine struct {
	SKU       string `json:"sku"`
	Quantity  int    `json:"quantity"`
	LineCents int    `json:"line_cents"`
}

type order struct {
	OrderID    string      `json:"order_id"`
	Status     string      `json:"status"`
	Items      []orderLine `json:"items"`
	TotalCents int         `json:"total_cents"`
}

func (s *shop) checkout(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("cart_id")
	c := s.carts[id]
	if c == nil || len(c.items) == 0 {
		errorBody(w, 409, "empty_cart")
		return
	}
	o := &order{Status: "confirmed", Items: []orderLine{}}
	for _, it := range c.items {
		p := s.product(it.SKU)
		if it.Quantity > p.Stock {
			errorBody(w, 409, "out_of_stock")
			return
		}
		line := it.Quantity * p.PriceCents
		o.Items = append(o.Items, orderLine{SKU: it.SKU, Quantity: it.Quantity, LineCents: line})
		o.TotalCents += line
	}
	for _, it := range c.items {
		s.product(it.SKU).Stock -= it.Quantity
	}
	o.OrderID = fmt.Sprintf("ord-%d", s.nextOrd)
	s.nextOrd++
	s.orders[o.OrderID] = o
	delete(s.carts, id)
	writeJSON(w, 201, o)
}

func (s *shop) getOrder(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := s.orders[r.PathValue("order_id")]
	if o == nil {
		empty(w, 404)
		return
	}
	writeJSON(w, 200, o)
}
