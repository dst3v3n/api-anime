package ports

import "context"

type CachePort interface {
	Exists(ctx context.Context, key string) (bool, error)
	Get(ctx context.Context, key string, dest interface{}) error
	Set(ctx context.Context, key string, value interface{}) error
	Delete(ctx context.Context, key string) error
}

type StorageToken interface {
	ExistsToken(ctx context.Context, key string) (bool, error)
	GetToken(ctx context.Context, key string) (string, error)
	SetToken(ctx context.Context, key string, value string) error
	DeleteToken(ctx context.Context, key string) error
	UpdateToken(ctx context.Context, key, value string) error
	UseToken(ctx context.Context, key string) (string, error)
}
