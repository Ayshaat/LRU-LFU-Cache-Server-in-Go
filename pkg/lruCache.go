package pkg

import (
	"context"
	"sync"
)

type LRUCache struct {
	capacity int
	cache    map[string]any
	order    []string
	mu       sync.Mutex
}

func NewLRUCache(capacity int) *LRUCache {
	return &LRUCache{
		capacity: capacity,
		cache:    make(map[string]any),
		order:    make([]string, 0, capacity),
	}
}

func (c *LRUCache) Get(ctx context.Context, key string) (any, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	val, ok := c.cache[key]
	if !ok {
		return nil, ErrNotFound
	}

	c.moveToFront(key)

	return val, nil
}

func (c *LRUCache) Set(ctx context.Context, key string, value any) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.cache[key]; ok {
		c.cache[key] = value
		c.moveToFront(key)

		return nil
	}

	if len(c.cache) >= c.capacity {
		lru := c.order[len(c.order)-1]
		delete(c.cache, lru)
		c.order = c.order[:len(c.order)-1]
	}

	c.cache[key] = value
	c.order = append([]string{key}, c.order...)

	return nil
}

func (c *LRUCache) moveToFront(key string) {
	for i, k := range c.order {
		if k == key {
			c.order = append(c.order[:i], c.order[i+1:]...)
			break
		}
	}

	c.order = append([]string{key}, c.order...)
}
