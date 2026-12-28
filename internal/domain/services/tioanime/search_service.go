package tioanime

import (
	"context"
	"fmt"

	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/domain/services/cacheaside"
	"github.com/dst3v3n/api-anime/internal/ports"
)

type searchService struct {
	scraper ports.ScraperPort
	cache   ports.CachePort
}

func (s *searchService) Search(ctx context.Context, anime string, page uint) (dto.Anime, error) {
	cacheKey := fmt.Sprintf("search-%s-%d", anime, page)
	return cacheaside.Cached(ctx, s.cache, cacheKey, func(ctx context.Context) (dto.Anime, error) {
		return s.scraper.SearchAnime(ctx, anime, page)
	})
}
