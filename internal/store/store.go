package store

import (
	"errors"
	"sync"
)

var (
	ErrNotFound          = errors.New("inventory item not found")
	ErrInsufficientStock = errors.New("insufficient stock")
)

type Item struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
	Reserved int    `json:"reserved"`
}

type Store struct {
	mu    sync.RWMutex
	items []Item
}

func New() *Store {
	return &Store{
		items: []Item{
			{SKU: "sku-001", Name: "keyboard", Quantity: 10},
			{SKU: "sku-002", Name: "mouse", Quantity: 20},
		},
	}
}

func (s *Store) List() []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]Item, len(s.items))
	copy(items, s.items)
	return items
}

func (s *Store) Reserve(sku string, quantity int) (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.items {
		if s.items[i].SKU != sku {
			continue
		}
		if s.items[i].Quantity < quantity {
			return Item{}, ErrInsufficientStock
		}

		s.items[i].Quantity -= quantity
		s.items[i].Reserved += quantity
		return s.items[i], nil
	}

	return Item{}, ErrNotFound
}
