package tioanime

import (
	"context"

	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/domain/services/cacheaside"
)

func (t *TioanimeService) RecentEpisode(ctx context.Context) ([]dto.RecentEpisode, error) {
	cacheKey := "RecentEpisode"
	return cacheaside.Cached(ctx, t.cache, cacheKey, func(ctx context.Context) ([]dto.RecentEpisode, error) {
		return t.scraperRecent.RecentEpisode(ctx)
	})
}

func (t *TioanimeService) RecentAnime(ctx context.Context) (dto.Anime, error) {
	cacheKey := "RecentAnime"
	return cacheaside.Cached(ctx, t.cache, cacheKey, func(ctx context.Context) (dto.Anime, error) {
		return t.scraperRecent.RecentAnime(ctx)
	})
}
