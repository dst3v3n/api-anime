package cachefactory

import (
	"github.com/dst3v3n/api-anime/internal/adapters/cache/memory"
	"github.com/dst3v3n/api-anime/internal/adapters/cache/valkey"
	"github.com/dst3v3n/api-anime/internal/config"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/ports"
)

type Storage struct {
	Cache ports.CachePort
	Token ports.StorageToken
	close func()
}

func NewStorage(cfg config.CacheConfig) (*Storage, error) {
	if !cfg.Enabled {
		return &Storage{
			Cache: valkey.NewNoop(),
			Token: memory.NewMemoryToken(),
			close: func() {},
		}, nil
	}

	client, err := valkey.NewCacheClient(cfg)
	if err != nil {
		return nil, apperrors.E("cachefactory", "NewStorage", apperrors.Classify(err), err)
	}

	return &Storage{
		Cache: valkey.NewValkeyCache(client),
		Token: valkey.NewValkeyToken(client),
		close: client.Close,
	}, nil
}

func (s *Storage) Close() { s.close() }
