package pkg

import (
	"context"
	"sync"
)

type simpleLFUNode struct {
	value any
	count int
}

type LFUCache struct {
	capacity int
	cache    map[string]*simpleLFUNode
	mu       sync.Mutex
}

func NewLFUCache(capacity int) *LFUCache {
	return &LFUCache{
		capacity: capacity,
		cache:    make(map[string]*simpleLFUNode),
	}
}

func (c *LFUCache) Get(ctx context.Context, key string) (any, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	node, ok := c.cache[key]
	if !ok {
		return nil, ErrNotFound
	}

	node.count++

	return node.value, nil
}

func (c *LFUCache) Set(ctx context.Context, key string, value any) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if node, ok := c.cache[key]; ok {
		node.value = value
		node.count++

		return nil
	}

	if len(c.cache) >= c.capacity {
		lfuKey := ""

		minCount := int(^uint(0) >> 1)
		for k, v := range c.cache {
			if v.count < minCount {
				minCount = v.count
				lfuKey = k
			}
		}

		delete(c.cache, lfuKey)
	}

	c.cache[key] = &simpleLFUNode{value: value, count: 1}

	return nil
}
