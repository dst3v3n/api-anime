package unit

import (
	"context"
	"fmt"
	"testing"

	cache "github.com/dst3v3n/api-anime/internal/adapters/cache/valkey"
	"github.com/dst3v3n/api-anime/internal/config"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/mocks"
	"github.com/valkey-io/valkey-go"
)

func TestCacheSet(t *testing.T) {
	testCases := []struct {
		name        string
		mock        interface{}
		key         string
		wantError   bool
		description string
	}{
		{
			name:        "establecer en caché exitoso recent-anime",
			mock:        mocks.MockAnimeRecent(),
			key:         "recent-anime",
			wantError:   false,
			description: "debe establecer correctamente el valor en caché sin errores",
		},
		{
			name:        "establecer en caché con error recent-anime",
			mock:        nil,
			key:         "recent-anime-1",
			wantError:   true,
			description: "debe manejar correctamente el error al establecer un valor no serializable en caché",
		},
		{
			name:        "establecer en caché exitoso recent-episode",
			mock:        mocks.MockRecentEpisodes(),
			key:         "recent-episode",
			wantError:   false,
			description: "debe establecer correctamente el valor en caché sin errores",
		},
		{
			name:        "establecer en caché error recent-episode",
			mock:        "hola mundo",
			key:         "recent-episode-1",
			wantError:   true,
			description: "debe manejar correctamente el error al establecer un valor no serializable en caché",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := config.GoCacheConfig()
			if err != nil {
				t.Fatalf("Error config cache %v", err)
			}
			initAddress := fmt.Sprintf("redis://%s:%d/%d", cfg.Host, cfg.Port, cfg.DB)

			client, err := valkey.NewClient(valkey.ClientOption{
				InitAddress: []string{initAddress},
				SelectDB:    cfg.DB,
				Username:    cfg.Username,
				Password:    cfg.Password,
			})
			if err != nil {
				t.Fatalf("error initializing Valkey client: %v", err)
			}
			cache := cache.NewValkeyCache(client)

			ctx := context.Background()

			cacheErr := cache.Set(ctx, tc.key, tc.mock)
			t.Log(cacheErr)
			if (cacheErr != nil) != tc.wantError {
				t.Errorf("Eror configuración de caché = %v, wantError %v", cacheErr, tc.wantError)
			}

			exist, err := cache.Exists(ctx, tc.key)
			if err != nil {
				t.Fatalf("error checking existence in cache: %v", err)
			}

			if !tc.wantError {
				if !exist {
					t.Errorf("La clave %s debería existir en caché pero no se encontró", tc.key)
				}
			}
		})
	}
}

func TestCacheGet(t *testing.T) {
	testCases := []struct {
		name         string
		key          string
		description  string
		wantError    bool
		variableType interface{}
	}{
		{
			name:         "obtener recent-anime exitoso",
			key:          "recent-anime",
			description:  "debe obtener correctamente el valor en caché sin errores",
			wantError:    false,
			variableType: dto.AnimeStruct{},
		},
		{
			name:         "obtener recent-anime fallido",
			key:          "recent-animes",
			description:  "debe manejar correctamente el error al obtener un valor no existente en caché",
			wantError:    true,
			variableType: dto.AnimeStruct{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := config.GoCacheConfig()
			if err != nil {
				t.Fatalf("Error config cache %v", err)
			}
			t.Log(cfg)

			initAddress := fmt.Sprintf("redis://%s:%d/%d", cfg.Host, cfg.Port, cfg.DB)

			client, err := valkey.NewClient(valkey.ClientOption{
				InitAddress: []string{initAddress},
				SelectDB:    cfg.DB,
				Username:    cfg.Username,
				Password:    cfg.Password,
			})
			if err != nil {
				t.Fatalf("error initializing Valkey client: %v", err)
			}
			data := tc.variableType

			cache := cache.NewValkeyCache(client)

			ctx := context.Background()

			error := cache.Get(ctx, tc.key, &data)
			if (error != nil) != tc.wantError {
				t.Errorf("Error obteniendo de caché = %v", err)
			}

			if !tc.wantError {
				if data == nil {
					t.Errorf("La variable debería haberse llenado con datos desde la caché")
				}
				t.Logf("Datos obtenidos de caché: %+v", data)
			}
		})
	}
}
