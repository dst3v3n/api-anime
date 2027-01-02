package tioanime

import (
	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/handlers/response"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/gin-gonic/gin"
)

func (anime *TioanimeHandler) RecentEpisode(c *gin.Context) {
	recentEpisode, err := anime.tioanime.RecentEpisode(c.Request.Context())
	if err != nil {
		response.Error(c, apperrors.Wrap("TioanimeHandler", "RecentEpisode", err))
		return
	}

	response.OK(c, recentEpisode)
}

func (anime *TioanimeHandler) RecentAnime(c *gin.Context) {
	recentAnime, err := anime.tioanime.RecentAnime(c.Request.Context())
	if err != nil {
		response.Error(c, apperrors.Wrap("TioanimeHandler", "RecentAnime", err))
		return
	}

	response.OK(c, recentAnime)
}
