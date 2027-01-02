package cachefactory

import (
	"time"

	"github.com/dst3v3n/api-anime/internal/adapters/cache/memory"
	"github.com/dst3v3n/api-anime/internal/adapters/cache/valkey"
	"github.com/dst3v3n/api-anime/internal/config"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/ports"
)

type Storage struct {
	Cache  ports.CachePort
	Token  ports.StorageToken
	Global ports.RateLimit
	IP     ports.RateLimit
	User   ports.RateLimit
	close  func()
}

func NewStorage(cfg config.CacheConfig) (*Storage, error) {
	if !cfg.Enabled {
		global, err := memory.New(100, time.Duration(10*time.Second))
		if err != nil {
			return nil, apperrors.Wrap("cachefactory", "NewStorage", err)
		}

		ip, err := memory.New(60, time.Duration(1*time.Minute))
		if err != nil {
			return nil, apperrors.Wrap("cachefactory", "NewStorage", err)
		}

		user, err := memory.New(30, time.Duration(1*time.Minute))
		if err != nil {
			return nil, apperrors.Wrap("cachefactory", "NewStorage", err)
		}

		return &Storage{
			Cache:  valkey.NewNoop(),
			Token:  memory.NewMemoryToken(),
			Global: global,
			IP:     ip,
			User:   user,
			close:  func() {},
		}, nil
	}

	client, err := valkey.NewCacheClient(cfg)
	if err != nil {
		return nil, apperrors.E("cachefactory", "NewStorage", apperrors.Classify(err), err)
	}
	global, err := valkey.New(100, time.Duration(10*time.Second), "global", client)
	if err != nil {
		client.Close()
		return nil, apperrors.Wrap("cachefactory", "NewStorage", err)
	}

	ip, err := valkey.New(60, time.Duration(1*time.Minute), "ip", client)
	if err != nil {
		client.Close()
		return nil, apperrors.Wrap("cachefactory", "NewStorage", err)
	}

	user, err := valkey.New(30, time.Duration(1*time.Minute), "user", client)
	if err != nil {
		client.Close()
		return nil, apperrors.Wrap("cachefactory", "NewStorage", err)
	}

	return &Storage{
		Cache:  valkey.NewValkeyCache(client),
		Token:  valkey.NewValkeyToken(client),
		Global: global,
		IP:     ip,
		User:   user,
		close:  client.Close,
	}, nil
}

func (s *Storage) Close() { s.close() }
