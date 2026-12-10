package store

import (
	"errors"
	"testing"
)

func TestListReturnsSeedData(t *testing.T) {
	t.Parallel()

	items := New().List()
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}
}

func TestReserveDecrementsAvailability(t *testing.T) {
	t.Parallel()

	s := New()
	item, err := s.Reserve("sku-001", 3)
	if err != nil {
		t.Fatalf("reserve returned error: %v", err)
	}
	if item.Quantity != 7 || item.Reserved != 3 {
		t.Fatalf("got quantity=%d reserved=%d, want 7/3", item.Quantity, item.Reserved)
	}
}

func TestReserveRejectsInsufficientStock(t *testing.T) {
	t.Parallel()

	_, err := New().Reserve("sku-001", 11)
	if !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("got error %v, want ErrInsufficientStock", err)
	}
}

func TestReserveRejectsUnknownSKU(t *testing.T) {
	t.Parallel()

	_, err := New().Reserve("sku-999", 1)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("got error %v, want ErrNotFound", err)
	}
}

func TestListReturnsCopy(t *testing.T) {
	t.Parallel()

	s := New()
	items := s.List()
	items[0].Name = "changed"
	if s.List()[0].Name == "changed" {
		t.Fatal("mutating the returned slice changed store state")
	}
}
