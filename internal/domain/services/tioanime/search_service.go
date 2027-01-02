package tioanime

import (
	"context"
	"fmt"

	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/domain/services/cacheaside"
)

func (t *TioanimeService) Search(ctx context.Context, anime string, page uint) (dto.Anime, error) {
	cacheKey := fmt.Sprintf("search-%s-%d", anime, page)
	return cacheaside.Cached(ctx, t.cache, cacheKey, func(ctx context.Context) (dto.Anime, error) {
		return t.scraper.SearchAnime(ctx, anime, page)
	})
}
