package valkey

import (
	"context"
	"time"

	"github.com/dst3v3n/api-anime/internal/config"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/ports"
	"github.com/valkey-io/valkey-go"
)

type ValkeyToken struct {
	client valkey.Client
	config config.CacheConfig
}

func NewValkeyToken(client valkey.Client) ports.StorageToken {
	enviroment, err := config.GoCacheConfig()
	if err != nil {
		return nil
	}
	return &ValkeyToken{
		client: client,
		config: enviroment,
	}
}

func (vt *ValkeyToken) ExistsToken(ctx context.Context, key string) (bool, error) {
	return vt.client.Do(ctx, vt.client.B().Exists().Key(key).Build()).AsBool()
}

func (vt *ValkeyToken) GetToken(ctx context.Context, key string) (string, error) {
	cmd := vt.client.B().Get().Key(key).Build()
	value, err := vt.client.Do(ctx, cmd).ToString()
	if valkey.IsValkeyNil(err) {
		return "", apperrors.E("ValkeyToken", "GetToken", apperrors.KindNotFound, apperrors.ErrTokenNotFound)
	}
	return value, err
}

func (vt *ValkeyToken) SetToken(ctx context.Context, key string, value string) error {
	cmd := vt.client.B().Set().Key(key).Value(value).Ex(24 * time.Hour).Build()
	return vt.client.Do(ctx, cmd).Error()
}

func (vt *ValkeyToken) UpdateToken(ctx context.Context, key string, value string) error {
	cmd := vt.client.B().Set().Key(key).Value(value).Xx().Keepttl().Build()
	err := vt.client.Do(ctx, cmd).Error()
	if valkey.IsValkeyNil(err) {
		return apperrors.E("ValkeyToken", "UpdateToken", apperrors.KindNotFound, apperrors.ErrTokenNotFound)
	}
	return err
}

func (vt *ValkeyToken) DeleteToken(ctx context.Context, key string) error {
	cmd := vt.client.B().Del().Key(key).Build()
	return vt.client.Do(ctx, cmd).Error()
}

func (vt *ValkeyToken) UseToken(ctx context.Context, key string) (string, error) {
	cmd := vt.client.B().Set().Key(key).Value("used").Xx().Get().Keepttl().Build()
	status, err := vt.client.Do(ctx, cmd).ToString()
	if valkey.IsValkeyNil(err) {
		return "", apperrors.E("ValkeyToken", "UseToken", apperrors.KindNotFound, apperrors.ErrTokenNotFound)
	}

	return status, err
}
