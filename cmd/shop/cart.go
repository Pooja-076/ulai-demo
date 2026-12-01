package main

import (
	"encoding/json"
	"net/http"
)

type cartItem struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

// cart keeps items in the order their skus were first added.
type cart struct {
	items []cartItem
}

type cartView struct {
	CartID     string     `json:"cart_id"`
	Items      []cartItem `json:"items"`
	TotalCents int        `json:"total_cents"`
}

func errorBody(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

// view must be called with s.mu held.
func (s *shop) view(id string) cartView {
	v := cartView{CartID: id, Items: []cartItem{}}
	if c := s.carts[id]; c != nil {
		v.Items = append(v.Items, c.items...)
		for _, it := range c.items {
			v.TotalCents += it.Quantity * s.product(it.SKU).PriceCents
		}
	}
	return v
}

func (s *shop) viewCart(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, 200, s.view(r.PathValue("cart_id")))
}

func (s *shop) addItem(w http.ResponseWriter, r *http.Request) {
	var req cartItem
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Quantity < 1 {
		errorBody(w, 400, "invalid_quantity")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.product(req.SKU)
	if p == nil {
		errorBody(w, 404, "unknown_sku")
		return
	}
	id := r.PathValue("cart_id")
	c := s.carts[id]
	if c == nil {
		c = &cart{}
	}
	idx := -1
	have := 0
	for i, it := range c.items {
		if it.SKU == req.SKU {
			idx, have = i, it.Quantity
		}
	}
	if have+req.Quantity > p.Stock {
		errorBody(w, 409, "out_of_stock")
		return
	}
	if idx >= 0 {
		c.items[idx].Quantity += req.Quantity
	} else {
		c.items = append(c.items, cartItem{SKU: req.SKU, Quantity: req.Quantity})
	}
	s.carts[id] = c
	writeJSON(w, 201, s.view(id))
}

func (s *shop) removeItem(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, sku := r.PathValue("cart_id"), r.PathValue("sku")
	if c := s.carts[id]; c != nil {
		kept := c.items[:0:0]
		for _, it := range c.items {
			if it.SKU != sku {
				kept = append(kept, it)
			}
		}
		c.items = kept
	}
	writeJSON(w, 200, s.view(id))
}
