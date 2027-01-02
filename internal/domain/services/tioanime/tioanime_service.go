package tioanime

import (
	"github.com/dst3v3n/api-anime/internal/adapters/scrapers/tioanime"
	"github.com/dst3v3n/api-anime/internal/ports"
)

type TioanimeService struct {
	scraper       ports.ScraperPort
	scraperRecent ports.RecentScraperPort
	cache         ports.CachePort
}

func NewTioanimeService(cache ports.CachePort) *TioanimeService {
	scraper := tioanime.NewClient()

	return &TioanimeService{
		scraper:       scraper,
		scraperRecent: scraper,
		cache:         cache,
	}
}
