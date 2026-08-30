package objectstore

import (
	"context"
	"io"
)

//go:generate go tool mockgen -destination=./mocks/mock_store.go -package=mocks github.com/kazemisoroush/pitstop/internal/objectstore Store

// Store is the only way the platform reaches the Ceph object gateway.
type Store interface {
	EnsureBucket(ctx context.Context) error
	Put(ctx context.Context, key string, body []byte, contentType string) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	List(ctx context.Context, prefix string) ([]ObjectInfo, error)
	Delete(ctx context.Context, keys []string) error
}
