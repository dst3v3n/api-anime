package tioanime

import (
	"context"
	"fmt"

	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/domain/services/cacheaside"
)

const serviceName = "tioanime"

func (t *TioanimeService) AnimeInfo(ctx context.Context, idAnime string) (dto.AnimeInfo, error) {
	const op = "AnimeInfo"

	if idAnime == "" {
		return dto.AnimeInfo{}, apperrors.E(serviceName, op, apperrors.KindInvalidInput, apperrors.ErrEmptyAnimeID)
	}

	id := cacheaside.NormalizeID(idAnime)
	cacheKey := fmt.Sprintf("anime-info-%s", id)

	info, err := cacheaside.Cached(ctx, t.cache, cacheKey, func(ctx context.Context) (dto.AnimeInfo, error) {
		return t.scraper.AnimeInfo(ctx, id)
	})
	if err != nil {
		return dto.AnimeInfo{}, apperrors.Wrap(serviceName, op, err)
	}
	return info, nil
}

func (t *TioanimeService) EpisodeStreamingProvider(ctx context.Context, idAnime string, episode uint) (dto.EpisodeStreamingProvider, error) {
	const op = "EpisodeStreamingProvider"

	if idAnime == "" {
		return dto.EpisodeStreamingProvider{}, apperrors.E(serviceName, op, apperrors.KindInvalidInput, apperrors.ErrEmptyAnimeID)
	}
	if episode == 0 {
		return dto.EpisodeStreamingProvider{}, apperrors.E(serviceName, op, apperrors.KindInvalidInput, apperrors.ErrInvalidEpisode)
	}

	id := cacheaside.NormalizeID(idAnime)
	cacheKey := fmt.Sprintf("episode-streaming-%s-%d", id, episode)

	res, err := cacheaside.Cached(ctx, t.cache, cacheKey, func(ctx context.Context) (dto.EpisodeStreamingProvider, error) {
		return t.scraper.EpisodeStreamingProvider(ctx, id, episode)
	})
	if err != nil {
		return dto.EpisodeStreamingProvider{}, apperrors.Wrap(serviceName, op, err)
	}
	return res, nil
}
