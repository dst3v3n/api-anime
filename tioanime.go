package apianime

import (
	"context"

	"github.com/dst3v3n/api-anime/internal/adapters/cachefactory"
	"github.com/dst3v3n/api-anime/internal/config"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/domain/services/tioanime"
	"github.com/dst3v3n/api-anime/types"
)

const serviceName = "apianime"

type Tioanime struct {
	service *tioanime.TioanimeService
	storage *cachefactory.Storage
}

func NewTioanime() (*Tioanime, error) {
	const op = "Tioanime"

	cfg, err := config.GoCacheConfig()
	if err != nil {
		return nil, apperrors.Wrap(serviceName, op+" cargar configuración de caché", err)
	}

	store, err := cachefactory.NewStorage(cfg)
	if err != nil {
		return nil, apperrors.Wrap(serviceName, op+" inicializar almacenamiento", err)
	}

	return &Tioanime{
		service: tioanime.NewTioanimeService(store.Cache),
		storage: store,
	}, nil
}

func (s *Tioanime) Close() {
	s.storage.Close()
}

func (s *Tioanime) Search(ctx context.Context, anime string, page uint) (types.Anime, error) {
	return s.service.Search(ctx, anime, page)
}

func (s *Tioanime) AnimeInfo(ctx context.Context, idAnime string) (types.AnimeInfo, error) {
	return s.service.AnimeInfo(ctx, idAnime)
}

func (s *Tioanime) EpisodeStreamingProvider(ctx context.Context, idAnime string, episode uint) (types.EpisodeStreamingProvider, error) {
	return s.service.EpisodeStreamingProvider(ctx, idAnime, episode)
}

func (s *Tioanime) RecentAnime(ctx context.Context) (types.Anime, error) {
	return s.service.RecentAnime(ctx)
}

func (s *Tioanime) RecentEpisode(ctx context.Context) ([]types.RecentEpisode, error) {
	return s.service.RecentEpisode(ctx)
}
