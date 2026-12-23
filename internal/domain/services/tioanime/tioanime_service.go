package tioanime

import (
	"context"

	"github.com/dst3v3n/api-anime/internal/adapters/scrapers/tioanime"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/ports"
)

type TioanimeService struct {
	search searchService
	recent recentService
	detail detailService
}

func NewTioanimeService(cache ports.CachePort) *TioanimeService {
	scraper := tioanime.NewClient()

	return &TioanimeService{
		search: searchService{
			scraper: scraper,
			cache:   cache,
		},
		recent: recentService{
			scraper: scraper,
			cache:   cache,
		},
		detail: detailService{
			scraper: scraper,
			cache:   cache,
		},
	}
}

func (a *TioanimeService) Search(ctx context.Context, anime string, page uint) (dto.Anime, error) {
	return a.search.Search(ctx, anime, page)
}

func (a *TioanimeService) RecentEpisode(ctx context.Context) ([]dto.RecentEpisode, error) {
	return a.recent.RecentEpisode(ctx)
}

func (a *TioanimeService) RecentAnime(ctx context.Context) (dto.Anime, error) {
	return a.recent.RecentAnime(ctx)
}

func (a *TioanimeService) AnimeInfo(ctx context.Context, idAnime string) (dto.AnimeInfo, error) {
	return a.detail.animeInfo(ctx, idAnime)
}

func (a *TioanimeService) EpisodeStreamingProvider(ctx context.Context, idAnime string, episode uint) (dto.EpisodeStreamingProvider, error) {
	return a.detail.episodeStreamingProvider(ctx, idAnime, episode)
}
