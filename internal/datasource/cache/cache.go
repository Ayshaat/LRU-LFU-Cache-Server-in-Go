package cache

import (
	"context"
	"homework_4/internal/datasource"
	"homework_4/pkg"
)

type Client struct {
	cache pkg.Cache
}

func New(c pkg.Cache) datasource.Datasource {
	return &Client{
		cache: c,
	}
}

func (c *Client) Set(ctx context.Context, key string, value any) error {
	return c.cache.Set(ctx, key, value)
}

func (c *Client) Get(ctx context.Context, key string) (any, error) {
	return c.cache.Get(ctx, key)
}
