package cache

import (
	"context"
	"homework_4/pkg"
)

type Client struct {
	cache pkg.Cache
}

func (c *Client) Set(ctx context.Context, key string, value any) error {
	//TODO implement me
	panic("implement me")
}

func (c *Client) Get(ctx context.Context, key string) (any, error) {
	//TODO implement me
	panic("implement me")
}
