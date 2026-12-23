package unit

import (
	"context"
	"errors"
	"net"
	"strconv"
	"testing"
	"time"

	cache "github.com/dst3v3n/api-anime/internal/adapters/cache/valkey"
	"github.com/dst3v3n/api-anime/internal/config"
	apperrors "github.com/dst3v3n/api-anime/internal/domain/errors"
	"github.com/dst3v3n/api-anime/internal/ports"
	"github.com/valkey-io/valkey-go"
)

func newTokenStore(t *testing.T) (ports.StorageToken, valkey.Client) {
	t.Helper()

	cfg, err := config.GoCacheConfig()
	if err != nil {
		t.Fatalf("error config cache: %v", err)
	}

	t.Log(cfg)

	client, err := valkey.NewClient(valkey.ClientOption{
		InitAddress: []string{net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))},
		SelectDB:    cfg.DB,
		Username:    cfg.Username,
		Password:    cfg.Password,
	})
	if err != nil {
		t.Fatalf("error initializing Valkey client: %v", err)
	}
	t.Cleanup(client.Close)

	store := cache.NewValkeyToken(client)
	if store == nil {
		t.Fatal("NewValkeyToken devolvió nil")
	}

	return store, client
}

func seedToken(t *testing.T, client valkey.Client, key, value string) {
	t.Helper()

	ctx := context.Background()
	cmd := client.B().Set().Key(key).Value(value).Ex(time.Minute).Build()
	if err := client.Do(ctx, cmd).Error(); err != nil {
		t.Fatalf("error sembrando la clave %s: %v", key, err)
	}

	t.Cleanup(func() {
		_ = client.Do(context.Background(), client.B().Del().Key(key).Build()).Error()
	})
}

func TestExistsToken(t *testing.T) {
	testCases := []struct {
		name      string
		key       string
		seed      bool
		want      bool
		wantError bool
	}{
		{
			name: "clave existente devuelve true",
			key:  "test:token:exists:present",
			seed: true,
			want: true,
		},
		{
			name: "clave inexistente devuelve false sin error",
			key:  "test:token:exists:missing",
			seed: false,
			want: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			store, client := newTokenStore(t)
			ctx := context.Background()

			if tc.seed {
				seedToken(t, client, tc.key, "jti-de-prueba")
			}

			got, err := store.ExistsToken(ctx, tc.key)
			if (err != nil) != tc.wantError {
				t.Fatalf("ExistsToken() error = %v, wantError %v", err, tc.wantError)
			}
			if got != tc.want {
				t.Errorf("ExistsToken() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestGetToken(t *testing.T) {
	testCases := []struct {
		name      string
		key       string
		seed      bool
		value     string
		wantError bool
	}{
		{
			name:  "clave existente devuelve su valor",
			key:   "test:token:get:present",
			seed:  true,
			value: "jti-de-prueba",
		},
		{
			name:      "clave inexistente devuelve error",
			key:       "test:token:get:missing",
			seed:      false,
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			store, client := newTokenStore(t)
			ctx := context.Background()

			if tc.seed {
				seedToken(t, client, tc.key, tc.value)
			}

			got, err := store.GetToken(ctx, tc.key)
			if (err != nil) != tc.wantError {
				t.Fatalf("GetToken() error = %v, wantError %v", err, tc.wantError)
			}

			if tc.wantError {
				if !errors.Is(err, apperrors.ErrTokenNotFound) {
					t.Errorf("GetToken() error = %v, se esperaba ErrTokenNotFound (clave inexistente)", err)
				}
				return
			}

			if got != tc.value {
				t.Errorf("GetToken() = %q, want %q", got, tc.value)
			}
		})
	}
}
