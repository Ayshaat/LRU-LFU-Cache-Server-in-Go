package datasource

import (
	"context"
)

type Datasource interface {
	Set(ctx context.Context, key string, value any) error
	Get(ctx context.Context, key string) (any, error)
}
