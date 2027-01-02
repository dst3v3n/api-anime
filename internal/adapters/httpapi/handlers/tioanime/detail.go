package tioanime

import (
	"strconv"

	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/handlers/response"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/gin-gonic/gin"
)

func (anime *TioanimeHandler) AnimeInfo(c *gin.Context) {
	idAnime := c.Param("id_anime")
	if idAnime == "" {
		response.Error(c, apperrors.E("TioanimeHandler", "AnimeInfo", apperrors.KindInvalidInput, apperrors.ErrRequiredField))
		return
	}

	animeInfo, err := anime.tioanime.AnimeInfo(c.Request.Context(), idAnime)
	if err != nil {
		response.Error(c, apperrors.Wrap("TioanimeHandler", "AnimeInfo", err))
		return
	}

	response.OK(c, animeInfo)
}

func (anime *TioanimeHandler) EpisodeStreamingProvider(c *gin.Context) {
	idAnime := c.Param("id_anime")
	if idAnime == "" {
		response.Error(c, apperrors.E("TioanimeHandler", "EpisodeStreamingProvider", apperrors.KindInvalidInput, apperrors.ErrRequiredField))
		return
	}

	episode := c.Param("episode")
	if episode == "" {
		response.Error(c, apperrors.E("TioanimeHandler", "EpisodeStreamingProvider", apperrors.KindInvalidInput, apperrors.ErrRequiredField))
		return
	}

	episodeUint, err := strconv.ParseUint(episode, 10, 64)
	if err != nil {
		response.Error(c, apperrors.E("TioanimeHandler", "EpisodeStreamingProvider", apperrors.KindInvalidInput, apperrors.ErrInvalidEpisode))
		return
	}

	streaming, err := anime.tioanime.EpisodeStreamingProvider(c.Request.Context(), idAnime, uint(episodeUint))
	if err != nil {
		response.Error(c, apperrors.Wrap("TioanimeHandler", "EpisodeStreamingProvider", err))
		return
	}

	response.OK(c, streaming)
}
