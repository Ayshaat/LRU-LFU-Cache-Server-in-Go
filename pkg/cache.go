package pkg

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("key not found")

type Cache interface {
	Set(ctx context.Context, key string, value any) error
	Get(ctx context.Context, key string) (any, error)
}
