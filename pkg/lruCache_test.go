package pkg

import (
	"context"
	"testing"
)

func TestLRUCache(t *testing.T) {
	cache := NewLRUCache(2)

	if err := cache.Set(context.Background(), "1", 1); err != nil {
		t.Fatalf("unexpected error on set: %v", err)
	}

	if err := cache.Set(context.Background(), "2", 2); err != nil {
		t.Fatalf("unexpected error on set: %v", err)
	}

	v, err := cache.Get(context.Background(), "1")
	if err != nil || v != 1 {
		t.Errorf("expected get (1)=1, got %v, err=%v", v, err)
	}

	if err := cache.Set(context.Background(), "3", 3); err != nil {
		t.Fatalf("unexpected error on set: %v", err)
	}

	_, err = cache.Get(context.Background(), "2")
	if err == nil {
		t.Errorf("expected get(2) to fail, got no error")
	}

	if err := cache.Set(context.Background(), "4", 4); err != nil {
		t.Fatalf("unexpected error on set: %v", err)
	}

	_, err = cache.Get(context.Background(), "1")
	if err == nil {
		t.Errorf("expected get(2) to fail, got no error")
	}

	v, err = cache.Get(context.Background(), "3")
	if err != nil || v != 3 {
		t.Errorf("expected get (1)=1, got %v, err=%v", v, err)
	}

	v, err = cache.Get(context.Background(), "4")
	if err != nil || v != 4 {
		t.Errorf("expected get (1)=1, got %v, err=%v", v, err)
	}
}
